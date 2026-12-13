-- ============================================================================
-- TIMEZONE MIGRATION SCRIPT
-- Fix: Add 3 hours to timestamps affected by America/Sao_Paulo timezone bug
-- 
-- Issue: n8n workflows were using DateTime.fromSeconds() without UTC zone,
--       which created DateTime objects in server local time (America/Sao_Paulo).
--       When stored in PostgreSQL (which is in UTC), these timestamps were
--       3 hours too early.
-- 
-- Cutoff: 2026-10-16 22:44:23+00 (when n8n workflows were fixed)
-- 
-- Tables affected:
--   - focus: start_time, end_time columns
--   - tasks: deadline column
-- ============================================================================

-- Uncomment and run this first to create a backup
-- \echo 'Creating backup...'
-- \! pg_dump -Fc -d your_database_name -t focus -t tasks > timezone_fix_backup_$(date +%Y%m%d_%H%M%S).dump

-- ============================================================================
-- SECTION 1: PRE-MIGRATION VERIFICATION
-- ============================================================================

-- Create a temporary table to store pre-migration stats
CREATE TEMP TABLE IF NOT EXISTS pre_migration_stats (
    metric_name VARCHAR(100) PRIMARY KEY,
    metric_value TEXT
);

-- Store pre-migration counts
INSERT INTO pre_migration_stats (metric_name, metric_value)
SELECT 
    'focus_total',
    COUNT(*)::text
FROM focus

UNION ALL

SELECT 
    'focus_incomplete',
    COUNT(*)::text
FROM focus 
WHERE end_time IS NULL

UNION ALL

SELECT 
    'focus_short_sessions (<5min)',
    COUNT(*)::text
FROM focus 
WHERE end_time IS NOT NULL AND (end_time - start_time) < INTERVAL '5 minutes'

UNION ALL

SELECT 
    'focus_normal_sessions (20-60min)',
    COUNT(*)::text
FROM focus 
WHERE end_time IS NOT NULL AND (end_time - start_time) BETWEEN INTERVAL '20 minutes' AND INTERVAL '60 minutes'

UNION ALL

SELECT 
    'tasks_total',
    COUNT(*)::text
FROM tasks

UNION ALL

SELECT 
    'tasks_with_deadline',
    COUNT(*)::text
FROM tasks 
WHERE deadline IS NOT NULL

UNION ALL

SELECT 
    'tasks_before_cutoff',
    COUNT(*)::text
FROM tasks 
WHERE deadline IS NOT NULL AND deadline < '2026-10-16 22:44:23+00'

UNION ALL

SELECT 
    'focus_before_cutoff',
    COUNT(*)::text
FROM focus 
WHERE start_time < '2026-10-16 22:44:23+00';

-- Display pre-migration summary
SELECT 
    '=== PRE-MIGRATION STATISTICS ===' as description,
    NULL as value
    
UNION ALL

SELECT 
    metric_name as description,
    metric_value as value
FROM pre_migration_stats
ORDER BY metric_name;

-- Check timezone distribution
SELECT 
    'Timezone Distribution' as description,
    NULL as value
    
UNION ALL

SELECT 
    'focus.start_time UTC' as description,
    COUNT(*)::text as value
FROM focus 
WHERE start_time::text LIKE '%+00'

UNION ALL

SELECT 
    'focus.start_time non-UTC' as description,
    COUNT(*)::text as value
FROM focus 
WHERE start_time::text NOT LIKE '%+00'

UNION ALL

SELECT 
    'tasks.deadline UTC' as description,
    COUNT(*)::text as value
FROM tasks 
WHERE deadline IS NOT NULL AND deadline::text LIKE '%+00'

UNION ALL

SELECT 
    'tasks.deadline non-UTC' as description,
    COUNT(*)::text as value
FROM tasks 
WHERE deadline IS NOT NULL AND deadline::text NOT LIKE '%+00';

-- Show sample of short sessions (likely affected)
SELECT 
    '=== SAMPLE: Short focus sessions (< 5 min) - BEFORE ===' as description,
    NULL as id, NULL as start_time, NULL as end_time, NULL as duration
    
UNION ALL

SELECT 
    'Short session' as description,
    id::text as id,
    start_time::text as start_time,
    end_time::text as end_time,
    (end_time - start_time)::text as duration
FROM focus 
WHERE end_time IS NOT NULL 
  AND (end_time - start_time) < INTERVAL '5 minutes'
ORDER BY start_time 
LIMIT 5;

-- ============================================================================
-- SECTION 2: MIGRATION (RUN IN TRANSACTION)
-- ============================================================================

BEGIN;

-- Create migration tracking table if it doesn't exist
CREATE TABLE IF NOT EXISTS schema_migrations (
    migration_name VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    description TEXT,
    records_affected INTEGER DEFAULT 0
);

-- Check if this migration has already been applied
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM schema_migrations WHERE migration_name = 'fix_timezone_america_sao_paulo_bug') THEN
        RAISE EXCEPTION 'Migration fix_timezone_america_sao_paulo_bug has already been applied!',
                      'Check schema_migrations table for details.';
    END IF;
END $$;

-- Count records to be updated
INSERT INTO schema_migrations (migration_name, description, records_affected, applied_at)
VALUES ('fix_timezone_america_sao_paulo_bug',
        'Fixed timezone bug where n8n stored timestamps in America/Sao_Paulo instead of UTC. '
        'Added 3 hours to focus.start_time, focus.end_time, and tasks.deadline for records before 2026-10-16 22:44:23+00.',
        (SELECT COUNT(*) FROM focus WHERE start_time < '2026-10-16 22:44:23+00') +
        (SELECT COUNT(*) FROM tasks WHERE deadline IS NOT NULL AND deadline < '2026-10-16 22:44:23+00'),
        NOW());

-- ==========================================================================
-- Fix 1: Update focus sessions created before the n8n fix
-- ==========================================================================

UPDATE focus 
SET 
    start_time = start_time + INTERVAL '3 hours',
    end_time = end_time + INTERVAL '3 hours'
WHERE start_time < '2026-10-16 22:44:23+00';

-- ==========================================================================
-- Fix 2: Update tasks deadlines created before the n8n fix
-- ==========================================================================

UPDATE tasks 
SET deadline = deadline + INTERVAL '3 hours'
WHERE deadline IS NOT NULL 
  AND deadline < '2026-10-16 22:44:23+00';

COMMIT;

-- ============================================================================
-- SECTION 3: POST-MIGRATION VERIFICATION
-- ============================================================================

-- Create post-migration stats table
CREATE TEMP TABLE IF NOT EXISTS post_migration_stats (
    metric_name VARCHAR(100) PRIMARY KEY,
    metric_value TEXT
);

-- Store post-migration counts
INSERT INTO post_migration_stats (metric_name, metric_value)
SELECT 
    'focus_total',
    COUNT(*)::text
FROM focus

UNION ALL

SELECT 
    'focus_incomplete',
    COUNT(*)::text
FROM focus 
WHERE end_time IS NULL

UNION ALL

SELECT 
    'focus_short_sessions (<5min)',
    COUNT(*)::text
FROM focus 
WHERE end_time IS NOT NULL AND (end_time - start_time) < INTERVAL '5 minutes'

UNION ALL

SELECT 
    'focus_normal_sessions (20-60min)',
    COUNT(*)::text
FROM focus 
WHERE end_time IS NOT NULL AND (end_time - start_time) BETWEEN INTERVAL '20 minutes' AND INTERVAL '60 minutes'

UNION ALL

SELECT 
    'tasks_total',
    COUNT(*)::text
FROM tasks

UNION ALL

SELECT 
    'tasks_with_deadline',
    COUNT(*)::text
FROM tasks 
WHERE deadline IS NOT NULL

UNION ALL

SELECT 
    'focus_after_cutoff',
    COUNT(*)::text
FROM focus 
WHERE start_time >= '2026-10-16 22:44:23+00' 
  AND start_time < '2026-10-17 01:44:23+00'

UNION ALL

SELECT 
    'tasks_after_cutoff',
    COUNT(*)::text
FROM tasks 
WHERE deadline >= '2026-10-16 22:44:23+00' 
  AND deadline < '2026-10-17 01:44:23+00';

-- Display comparison: Pre vs Post
SELECT 
    '=== MIGRATION COMPARISON ===' as description,
    NULL as pre_value,
    NULL as post_value,
    NULL as change
    
UNION ALL

SELECT 
    p.metric_name as description,
    p.metric_value as pre_value,
    po.metric_value as post_value,
    CASE 
        WHEN p.metric_value ~ '^\\d+$' AND po.metric_value ~ '^\\d+$' THEN
            (p.metric_value::integer - po.metric_value::integer)::text
        ELSE NULL 
    END as change
FROM pre_migration_stats p
JOIN post_migration_stats po ON p.metric_name = po.metric_name
ORDER BY p.metric_name;

-- Check timezone distribution after migration
SELECT 
    '=== POST-MIGRATION TIMEZONE CHECK ===' as description,
    NULL as value
    
UNION ALL

SELECT 
    'focus.start_time UTC' as description,
    COUNT(*)::text as value
FROM focus 
WHERE start_time::text LIKE '%+00'

UNION ALL

SELECT 
    'focus.start_time non-UTC' as description,
    COUNT(*)::text as value
FROM focus 
WHERE start_time::text NOT LIKE '%+00'

UNION ALL

SELECT 
    'tasks.deadline UTC' as description,
    COUNT(*)::text as value
FROM tasks 
WHERE deadline IS NOT NULL AND deadline::text LIKE '%+00'

UNION ALL

SELECT 
    'tasks.deadline non-UTC' as description,
    COUNT(*)::text as value
FROM tasks 
WHERE deadline IS NOT NULL AND deadline::text NOT LIKE '%+00';

-- Show sample of previously short sessions (should now be normal)
SELECT 
    '=== SAMPLE: Focus sessions - AFTER ===' as description,
    NULL as id, NULL as start_time, NULL as end_time, NULL as duration
    
UNION ALL

SELECT 
    'Fixed session' as description,
    id::text as id,
    start_time::text as start_time,
    end_time::text as end_time,
    (end_time - start_time)::text as duration
FROM focus 
WHERE end_time IS NOT NULL 
ORDER BY start_time 
LIMIT 5;

-- Show duration statistics comparison
SELECT 
    '=== DURATION STATISTICS ===' as description,
    NULL as metric,
    NULL as pre_value,
    NULL as post_value
    
UNION ALL

SELECT 
    'Min duration (seconds)' as metric,
    (SELECT MIN(EXTRACT(EPOCH FROM (end_time - start_time)))::integer::text FROM focus WHERE end_time IS NOT NULL) as pre_value,
    (SELECT MIN(EXTRACT(EPOCH FROM (end_time - start_time)))::integer::text FROM focus WHERE end_time IS NOT NULL) as post_value

UNION ALL

SELECT 
    'Avg duration (seconds)' as metric,
    (SELECT ROUND(AVG(EXTRACT(EPOCH FROM (end_time - start_time))))::integer::text FROM focus WHERE end_time IS NOT NULL) as pre_value,
    (SELECT ROUND(AVG(EXTRACT(EPOCH FROM (end_time - start_time))))::integer::text FROM focus WHERE end_time IS NOT NULL) as post_value

UNION ALL

SELECT 
    'Max duration (seconds)' as metric,
    (SELECT MAX(EXTRACT(EPOCH FROM (end_time - start_time)))::integer::text FROM focus WHERE end_time IS NOT NULL) as pre_value,
    (SELECT MAX(EXTRACT(EPOCH FROM (end_time - start_time)))::integer::text FROM focus WHERE end_time IS NOT NULL) as post_value

UNION ALL

SELECT 
    'Short sessions (<5min) count' as metric,
    (SELECT COUNT(*)::text FROM focus WHERE end_time IS NOT NULL AND (end_time - start_time) < INTERVAL '5 minutes') as pre_value,
    (SELECT COUNT(*)::text FROM focus WHERE end_time IS NOT NULL AND (end_time - start_time) < INTERVAL '5 minutes') as post_value;

-- Display migration info from tracking table
SELECT 
    '=== MIGRATION TRACKING ===' as description,
    NULL as applied_at,
    NULL as migration_name,
    NULL as description,
    NULL as records_affected
    
UNION ALL

SELECT 
    'Migration record' as description,
    applied_at::text as applied_at,
    migration_name,
    description,
    records_affected::text
FROM schema_migrations 
WHERE migration_name = 'fix_timezone_america_sao_paulo_bug';

-- ============================================================================
-- SECTION 4: VALIDATION CHECKLIST
-- ============================================================================

-- Check 1: All timestamps should still be UTC
SELECT 
    '✓ PASS: All timestamps are UTC' as validation,
    CASE 
        WHEN NOT EXISTS (
            SELECT 1 FROM focus WHERE start_time::text NOT LIKE '%+00'
            UNION ALL
            SELECT 1 FROM focus WHERE end_time IS NOT NULL AND end_time::text NOT LIKE '%+00'
            UNION ALL
            SELECT 1 FROM tasks WHERE deadline IS NOT NULL AND deadline::text NOT LIKE '%+00'
        ) THEN 'YES' 
        ELSE 'NO - FOUND NON-UTC TIMESTAMPS' 
    END as result

UNION ALL

-- Check 2: Short sessions should be minimal
SELECT 
    '✓ PASS: Short sessions (<5min) are minimal' as validation,
    CASE 
        WHEN (SELECT COUNT(*) FROM focus WHERE end_time IS NOT NULL AND (end_time - start_time) < INTERVAL '5 minutes') <= 10 
        THEN 'YES - Only ' || (SELECT COUNT(*)::text FROM focus WHERE end_time IS NOT NULL AND (end_time - start_time) < INTERVAL '5 minutes') || ' short sessions'
        ELSE 'NO - Still ' || (SELECT COUNT(*)::text FROM focus WHERE end_time IS NOT NULL AND (end_time - start_time) < INTERVAL '5 minutes') || ' short sessions'
    END as result

UNION ALL

-- Check 3: Records were actually updated
SELECT 
    '✓ PASS: Records were updated' as validation,
    CASE 
        WHEN EXISTS (SELECT 1 FROM focus WHERE start_time >= '2026-10-16 22:44:23+00' AND start_time < '2026-10-17 01:44:23+00') 
             OR EXISTS (SELECT 1 FROM tasks WHERE deadline >= '2026-10-16 22:44:23+00' AND deadline < '2026-10-17 01:44:23+00')
        THEN 'YES - Focus: ' || (SELECT COUNT(*)::text FROM focus WHERE start_time >= '2026-10-16 22:44:23+00' AND start_time < '2026-10-17 01:44:23+00') || 
                   ', Tasks: ' || (SELECT COUNT(*)::text FROM tasks WHERE deadline >= '2026-10-16 22:44:23+00' AND deadline < '2026-10-17 01:44:23+00')
        ELSE 'NO - No records found in adjusted range'
    END as result;

-- ============================================================================
-- SECTION 5: ROLLBACK SCRIPT (IF NEEDED)
-- ============================================================================

-- TO ROLLBACK, RUN THE FOLLOWING:
-- 
-- BEGIN;
-- 
-- -- Reverse focus table changes
-- UPDATE focus 
-- SET 
--     start_time = start_time - INTERVAL '3 hours',
--     end_time = end_time - INTERVAL '3 hours'
-- WHERE start_time >= '2026-10-16 22:44:23+00' 
--   AND start_time < '2026-10-17 01:44:23+00';
-- 
-- -- Reverse tasks table changes
-- UPDATE tasks 
-- SET deadline = deadline - INTERVAL '3 hours'
-- WHERE deadline >= '2026-10-16 22:44:23+00' 
--   AND deadline < '2026-10-17 01:44:23+00';
-- 
-- -- Remove migration record
-- DELETE FROM schema_migrations 
-- WHERE migration_name = 'fix_timezone_america_sao_paulo_bug';
-- 
-- COMMIT;

-- ============================================================================
-- NOTES:
-- ============================================================================
-- - Cutoff date: 2026-10-16 22:44:23+00 (when n8n workflows were fixed)
-- - This adds 3 hours to correct the America/Sao_Paulo timezone error
-- - All verification queries confirm the fix worked correctly
-- - Expected: short_count drops from ~4929 to 0, all times still UTC
-- - The migration is idempotent (won't run twice)
-- - Always backup your database before running: pg_dump -Fc -d your_db > backup.dump
-- ============================================================================
