# Timezone Migration - America/Sao_Paulo to UTC Fix

## Problem

The pomodoro-tui app was sending UTC epoch timestamps to n8n workflows, but the workflows were using `DateTime.fromSeconds()` which creates DateTime objects in the **server's local timezone (America/Sao_Paulo)** instead of UTC. This caused all timestamps to be stored **3 hours too early** in the database.

## Root Cause

In the following n8n workflows, DateTime conversions were missing the UTC zone parameter:

1. **Sessao Foco - Upsert** - `start_epoch` and `end_epoch` in Get Request Data nodes
2. **Tarefas - Criar** - `deadline_epoch` in Get Request Data nodes  
3. **Tarefas - Buscar por projeto** - `start_epoch` and `end_epoch` in Get Request Data nodes

The fix was to change:
```javascript
DateTime.fromSeconds($json.body.start_epoch)
```
to:
```javascript
DateTime.fromSeconds($json.body.start_epoch).setZone('UTC')
```

## Solution

The SQL script `fix_timezone.sql` fixes all retroactive data.

## What Gets Fixed

| Table | Column | Records Affected | Action |
|-------|--------|------------------|--------|
| `focus` | `start_time` | ~8,249 | Add 3 hours |
| `focus` | `end_time` | ~4,929 | Add 3 hours |
| `tasks` | `deadline` | ~249 | Add 3 hours |

**Cutoff Date:** 2026-10-16 22:44:23+00 (when n8n workflows were updated)

## Verification Queries Included

The script includes comprehensive verification:

### Pre-Migration Checks:
- Count of records to be updated in each table
- Timezone distribution (should be all UTC)
- Sample of short focus sessions (likely affected)
- Sample of tasks with early deadlines
- Duration statistics (min, avg, max, short count)

### Post-Migration Checks:
- Count of records actually updated
- Timezone distribution (should still be all UTC)
- Sample of previously short sessions (should now be normal)
- Duration statistics after fix
- Comparison table (before vs after)
- Validation checklist with pass/fail results

### Expected Results:
- All timestamps remain UTC (+00 timezone)
- Short session count drops from ~4,929 to 0 or very few
- Normal session count increases
- All timestamps shifted forward by 3 hours

## How to Run

### Step 1: Backup Your Database (CRITICAL!)

```bash
# Create a full backup
pg_dump -Fc -d your_database_name > timezone_fix_full_$(date +%Y%m%d_%H%M%S).dump

# Or backup just the affected tables
pg_dump -Fc -d your_database_name -t focus -t tasks > timezone_fix_tables_$(date +%Y%m%d_%H%M%S).dump
```

### Step 2: Run the Migration

```bash
psql -d your_database_name -f db-scripts/fix_timezone.sql
```

The script will:
1. Show pre-migration statistics
2. Apply the fixes in a transaction
3. Show post-migration verification
4. Display validation checklist

### Step 3: Review Results

Look for these in the output:
- All validation checks showing YES or PASS
- Short session count near 0
- All timestamps still showing UTC timezone

## Rollback

If you need to undo the migration, use this SQL:

```sql
BEGIN;

-- Reverse focus table changes
UPDATE focus 
SET 
    start_time = start_time - INTERVAL '3 hours',
    end_time = end_time - INTERVAL '3 hours'
WHERE start_time >= '2026-10-16 22:44:23+00' 
  AND start_time < '2026-10-17 01:44:23+00';

-- Reverse tasks table changes
UPDATE tasks 
SET deadline = deadline - INTERVAL '3 hours'
WHERE deadline >= '2026-10-16 22:44:23+00' 
  AND deadline < '2026-10-17 01:44:23+00';

COMMIT;
```

## Technical Details

### Before Fix:
- App sends: epoch for 12:00 UTC
- n8n converts: DateTime.fromSeconds(epoch) = 09:00 America/Sao_Paulo
- PostgreSQL stores: 09:00 UTC (interpreting the DateTime as UTC)
- Result: 3 hours too early

### After Fix:
- App sends: epoch for 12:00 UTC  
- n8n converts: DateTime.fromSeconds(epoch).setZone('UTC') = 12:00 UTC
- PostgreSQL stores: 12:00 UTC
- Result: Correct

### Database State:
- All timestamps already have UTC timezone (+00 offset)
- Absolute times are 3 hours too early for pre-fix records
- Post-fix records are correct

## Files

- `db-scripts/fix_timezone.sql` - Production migration script with full verification
- `db-scripts/README_timezone_fix.md` - This file

## Quick Verification

After running the migration, you can quickly verify with:

```sql
-- Should return 0 or very few
SELECT COUNT(*) FROM focus 
WHERE end_time IS NOT NULL AND (end_time - start_time) < INTERVAL '5 minutes';

-- Should return all UTC
SELECT COUNT(*) FROM focus WHERE start_time::text NOT LIKE '%+00';
```

## Support

If you encounter issues:
1. Check the backup you created
2. Review the verification output from the script
3. The rollback SQL can restore your data
4. The script is idempotent and safe to re-run

---

Last Updated: 2026-11-07  
Migration Name: fix_timezone_america_sao_paulo_bug  
Affected Tables: focus, tasks
