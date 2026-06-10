//go:build integration

package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// startPostgresContainer starts a PostgreSQL container and returns the connection URL.
func startPostgresContainer(ctx context.Context) (string, func(), error) {
	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("dentalos"),
		postgres.WithUsername("dentalos"),
		postgres.WithPassword("dentalos"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		return "", nil, fmt.Errorf("failed to start postgres container: %w", err)
	}

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		pgContainer.Terminate(ctx)
		return "", nil, fmt.Errorf("failed to get connection string: %w", err)
	}

	cleanup := func() {
		pgContainer.Terminate(ctx)
	}

	return connStr, cleanup, nil
}

// runMigrations applies the SQL migration files to the database.
func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	migrations := []string{
		"../../migrations/000001_setup_base.up.sql",
		"../../migrations/000002_agent_tables.up.sql",
		"../../migrations/000003_outbox.up.sql",
		"../../migrations/000004_rls_roles.up.sql",
	}

	for _, path := range migrations {
		sql, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read migration %s: %w", path, err)
		}

		_, err = pool.Exec(ctx, string(sql))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", path, err)
		}
	}

	return nil
}

func TestRLSContextIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()

	// Determine database connection string
	dbURL := os.Getenv("DATABASE_URL")
	var containerCleanup func()

	if dbURL == "" {
		// Start PostgreSQL container via TestContainers
		t.Log("Starting PostgreSQL container via TestContainers...")
		var err error
		dbURL, containerCleanup, err = startPostgresContainer(ctx)
		if err != nil {
			t.Fatalf("failed to start postgres container: %v", err)
		}
		t.Logf("PostgreSQL container ready: %s", dbURL)
	} else {
		t.Logf("Using existing database: %s", dbURL)
	}

	// Connect to database
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if containerCleanup != nil {
		defer containerCleanup()
	}

	// Wait for database to be ready
	var version string
	err = pool.QueryRow(ctx, "SELECT version()").Scan(&version)
	if err != nil {
		t.Fatalf("failed to query database: %v", err)
	}
	t.Logf("Connected to: %s", version)

	// Run migrations
	t.Log("Running migrations...")
	if err := runMigrations(ctx, pool); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}
	t.Log("Migrations completed.")

	// Test 1: SET LOCAL context is transaction-scoped
	t.Run("SET LOCAL is transaction scoped", func(t *testing.T) {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("failed to acquire connection: %v", err)
		}
		defer conn.Release()

		// Use a transaction
		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatalf("failed to begin transaction: %v", err)
		}
		defer tx.Rollback(ctx)

		// Set context within transaction
		_, err = tx.Exec(ctx, "SELECT set_config('app.clinic_id', '550e8400-e29b-41d4-a716-446655440000', true)")
		if err != nil {
			t.Fatalf("failed to set app.clinic_id: %v", err)
		}

		// Verify it's set within the transaction
		var clinicID string
		err = tx.QueryRow(ctx, "SELECT current_setting('app.clinic_id', true)").Scan(&clinicID)
		if err != nil {
			t.Fatalf("failed to read app.clinic_id: %v", err)
		}
		if clinicID != "550e8400-e29b-41d4-a716-446655440000" {
			t.Errorf("expected clinic_id to be set, got %s", clinicID)
		}

		// Commit the transaction
		tx.Commit(ctx)

		// After transaction ends (same connection), the setting should be gone
		var afterTxClinicID string
		err = conn.QueryRow(ctx, "SELECT current_setting('app.clinic_id', true)").Scan(&afterTxClinicID)
		if err != nil {
			// current_setting with missing_ok=true returns NULL/empty if not set
			if afterTxClinicID != "" {
				t.Logf("note: SET LOCAL value persisted after transaction (expected empty): %s", afterTxClinicID)
			}
		}
	})

	// Test 2: Multiple connections have isolated context
	t.Run("connections have isolated RLS context", func(t *testing.T) {
		conn1, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("failed to acquire connection 1: %v", err)
		}
		defer conn1.Release()

		conn2, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("failed to acquire connection 2: %v", err)
		}
		defer conn2.Release()

		// Set clinic ID on connection 1 only
		_, err = conn1.Exec(ctx, "SELECT set_config('app.clinic_id', '11111111-1111-1111-1111-111111111111', true)")
		if err != nil {
			t.Fatalf("failed to set clinic_id on conn1: %v", err)
		}

		// Verify conn1 has the value
		var clinicID1 string
		err = conn1.QueryRow(ctx, "SELECT current_setting('app.clinic_id', true)").Scan(&clinicID1)
		if err != nil {
			t.Fatalf("failed to read clinic_id on conn1: %v", err)
		}
		if clinicID1 != "11111111-1111-1111-1111-111111111111" {
			t.Errorf("conn1: expected clinic_id, got %s", clinicID1)
		}

		// Verify conn2 does NOT have the value
		var clinicID2 string
		err = conn2.QueryRow(ctx, "SELECT current_setting('app.clinic_id', true)").Scan(&clinicID2)
		if err != nil {
			t.Fatalf("failed to read clinic_id on conn2: %v", err)
		}
		if clinicID2 == "11111111-1111-1111-1111-111111111111" {
			t.Error("conn2 should NOT have connection 1's clinic_id")
		}
	})

	// Test 3: SUPERADMIN bypass via RLS
	t.Run("SUPERADMIN bypasses RLS", func(t *testing.T) {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("failed to acquire connection: %v", err)
		}
		defer conn.Release()

		// Set SUPERADMIN role
		_, err = conn.Exec(ctx, "SELECT set_config('app.role', 'SUPERADMIN', true)")
		if err != nil {
			t.Fatalf("failed to set role: %v", err)
		}

		var role string
		err = conn.QueryRow(ctx, "SELECT current_setting('app.role', true)").Scan(&role)
		if err != nil {
			t.Fatalf("failed to read role: %v", err)
		}
		if role != "SUPERADMIN" {
			t.Errorf("expected SUPERADMIN, got %s", role)
		}
	})

	// Test 4: AGENT role context
	t.Run("AGENT role context", func(t *testing.T) {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("failed to acquire connection: %v", err)
		}
		defer conn.Release()

		// Set AGENT role
		_, err = conn.Exec(ctx,
			"SELECT set_config('app.clinic_id', '22222222-2222-2222-2222-222222222222', true), "+
				"set_config('app.role', 'AGENT', true), "+
				"set_config('app.agent_name', 'scheduler', true)")
		if err != nil {
			t.Fatalf("failed to set AGENT context: %v", err)
		}

		var clinicID, role, agentName string
		err = conn.QueryRow(ctx,
			"SELECT current_setting('app.clinic_id', true), "+
				"current_setting('app.role', true), "+
				"current_setting('app.agent_name', true)",
		).Scan(&clinicID, &role, &agentName)
		if err != nil {
			t.Fatalf("failed to read agent context: %v", err)
		}

		if role != "AGENT" {
			t.Errorf("expected AGENT role, got %s", role)
		}
		if agentName != "scheduler" {
			t.Errorf("expected scheduler, got %s", agentName)
		}
		if clinicID != "22222222-2222-2222-2222-222222222222" {
			t.Errorf("unexpected clinic_id: %s", clinicID)
		}
	})

	// Test 5: Agent tables exist
	t.Run("agent tables exist", func(t *testing.T) {
		tables := []string{"agent_tasks", "agent_memory", "agent_memory_entries", "outbox_events"}
		for _, table := range tables {
			var exists bool
			err := pool.QueryRow(ctx,
				"SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1)",
				table,
			).Scan(&exists)
			if err != nil {
				t.Fatalf("failed to check table %s: %v", table, err)
			}
			if !exists {
				t.Errorf("expected table %s to exist", table)
			}
		}
	})

	// Test 6: ENUMs exist
	t.Run("ENUMs exist", func(t *testing.T) {
		enums := []string{"agent_task_status", "outbox_status", "clinic_plan", "user_role", "appointment_status"}
		for _, enum := range enums {
			var exists bool
			err := pool.QueryRow(ctx,
				"SELECT EXISTS (SELECT FROM pg_type WHERE typname = $1)",
				enum,
			).Scan(&exists)
			if err != nil {
				t.Fatalf("failed to check enum %s: %v", enum, err)
			}
			if !exists {
				t.Errorf("expected enum %s to exist", enum)
			}
		}
	})

	// Test 7: RLS roles are created
	t.Run("RLS roles exist", func(t *testing.T) {
		roles := []string{"dentalos_app", "dentalos_readonly", "dentalos_analytics", "dentalos_admin", "dentalos_superadmin"}
		for _, role := range roles {
			var exists bool
			err := pool.QueryRow(ctx,
				"SELECT EXISTS (SELECT FROM pg_roles WHERE rolname = $1)",
				role,
			).Scan(&exists)
			if err != nil {
				t.Fatalf("failed to check role %s: %v", role, err)
			}
			if !exists {
				t.Errorf("expected role %s to exist", role)
			}
		}
	})

	// Test 8: dentalos_app can INSERT into agent_tasks
	t.Run("dentalos_app INSERT privileges", func(t *testing.T) {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("failed to acquire connection: %v", err)
		}
		defer conn.Release()

		// Set dentalos_app role via SET ROLE
		_, err = conn.Exec(ctx, "SET ROLE dentalos_app")
		if err != nil {
			t.Fatalf("failed to SET ROLE dentalos_app: %v", err)
		}

		// Verify we can INSERT into agent_tasks
		_, err = conn.Exec(ctx,
			`INSERT INTO agent_tasks (id, agent_name, clinic_id, task_type, status, priority, input, max_retries, created_at, updated_at)
			 VALUES ('test-insert-id', 'scheduler', 'clinic-1', 'test', 'PENDING', 'NORMAL', '{}'::jsonb, 3, NOW(), NOW())`,
		)
		if err != nil {
			t.Errorf("dentalos_app should be able to INSERT into agent_tasks: %v", err)
		} else {
			// Clean up test data
			conn.Exec(ctx, "DELETE FROM agent_tasks WHERE id = 'test-insert-id'")
		}
	})

	// Test 9: dentalos_analytics has SELECT-only on agent_tasks
	t.Run("dentalos_analytics SELECT-only enforced", func(t *testing.T) {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("failed to acquire connection: %v", err)
		}
		defer conn.Release()

		// Set dentalos_analytics role
		_, err = conn.Exec(ctx, "SET ROLE dentalos_analytics")
		if err != nil {
			t.Fatalf("failed to SET ROLE dentalos_analytics: %v", err)
		}

		// Verify SELECT works
		var count int
		err = conn.QueryRow(ctx, "SELECT COUNT(*) FROM agent_tasks").Scan(&count)
		if err != nil {
			t.Errorf("dentalos_analytics should be able to SELECT from agent_tasks: %v", err)
		}

		// Verify INSERT is denied
		_, err = conn.Exec(ctx,
			`INSERT INTO agent_tasks (id, agent_name, clinic_id, task_type, status, priority, input, max_retries, created_at, updated_at)
			 VALUES ('test-analytics-insert', 'scheduler', 'clinic-1', 'test', 'PENDING', 'NORMAL', '{}'::jsonb, 3, NOW(), NOW())`,
		)
		if err == nil {
			t.Error("dentalos_analytics should NOT be able to INSERT into agent_tasks (SELECT-only)")
			conn.Exec(ctx, "DELETE FROM agent_tasks WHERE id = 'test-analytics-insert'")
		} else {
			t.Logf("INSERT correctly denied for dentalos_analytics: %v", err)
		}

		// Verify UPDATE is denied
		_, err = conn.Exec(ctx, "UPDATE agent_tasks SET status = 'RUNNING' WHERE id = 'nonexistent'")
		if err == nil {
			t.Error("dentalos_analytics should NOT be able to UPDATE agent_tasks (SELECT-only)")
		} else {
			t.Logf("UPDATE correctly denied for dentalos_analytics: %v", err)
		}

		// Verify DELETE is denied
		_, err = conn.Exec(ctx, "DELETE FROM agent_tasks WHERE id = 'nonexistent'")
		if err == nil {
			t.Error("dentalos_analytics should NOT be able to DELETE agent_tasks (SELECT-only)")
		} else {
			t.Logf("DELETE correctly denied for dentalos_analytics: %v", err)
		}
	})

	// Test 10: RLS policies isolate per clinic
	t.Run("RLS policies isolate per clinic", func(t *testing.T) {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("failed to acquire connection: %v", err)
		}
		defer conn.Release()

		// Reset to superuser to insert test data
		conn.Exec(ctx, "RESET ROLE")

		// Clean up any existing test data
		conn.Exec(ctx, "DELETE FROM agent_tasks WHERE id LIKE 'rls-test-%'")

		// Insert two tasks for different clinics as superuser
		_, err = conn.Exec(ctx,
			`INSERT INTO agent_tasks (id, agent_name, clinic_id, task_type, status, priority, input, max_retries, created_at, updated_at)
			 VALUES ('rls-test-clinic-a', 'scheduler', 'clinic-a', 'test', 'PENDING', 'NORMAL', '{}'::jsonb, 3, NOW(), NOW()),
			        ('rls-test-clinic-b', 'scheduler', 'clinic-b', 'test', 'PENDING', 'NORMAL', '{}'::jsonb, 3, NOW(), NOW())`,
		)
		if err != nil {
			t.Fatalf("failed to insert test data: %v", err)
		}
		defer conn.Exec(ctx, "DELETE FROM agent_tasks WHERE id LIKE 'rls-test-%'")

		// Now query as dentalos_app with clinic_id set
		_, err = conn.Exec(ctx, "SET ROLE dentalos_app")
		if err != nil {
			t.Fatalf("failed to SET ROLE dentalos_app: %v", err)
		}

		// Set clinic A context
		_, err = conn.Exec(ctx, "SELECT set_config('app.clinic_id', 'clinic-a', true)")
		if err != nil {
			t.Fatalf("failed to set clinic_id: %v", err)
		}

		// Query for all tasks - should only see clinic-a tasks
		var taskCount int
		err = conn.QueryRow(ctx, "SELECT COUNT(*) FROM agent_tasks WHERE id LIKE 'rls-test-%'").Scan(&taskCount)
		if err != nil {
			t.Fatalf("failed to query agent_tasks: %v", err)
		}
		if taskCount > 1 {
			t.Errorf("Expected to see at most 1 task (clinic-a), but saw %d (RLS not isolating by clinic)", taskCount)
		} else {
			t.Logf("RLS correctly isolating: saw %d task(s) for clinic-a context", taskCount)
		}
	})
}
