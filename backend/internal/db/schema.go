package db

import (
	"context"
	"database/sql"
	"fmt"
)

func EnsureSchema(ctx context.Context, database *sql.DB) error {
	// Keep schema initialization idempotent so server and initdb can both call it safely.
	statements := []string{
		`CREATE TABLE IF NOT EXISTS tacet_records (
			id BIGSERIAL PRIMARY KEY,
			date DATE NOT NULL,
			player_id TEXT NOT NULL,
			gold_tubes INTEGER NOT NULL DEFAULT 0,
			purple_tubes INTEGER NOT NULL DEFAULT 0,
			claim_count INTEGER NOT NULL DEFAULT 1,
			sola_level INTEGER NOT NULL DEFAULT 8,
			created_by_user_id BIGINT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tacet_records_date ON tacet_records(date)`,
		`CREATE INDEX IF NOT EXISTS idx_tacet_records_player_id ON tacet_records(player_id)`,
		`CREATE TABLE IF NOT EXISTS ascension_records (
			id BIGSERIAL PRIMARY KEY,
			date DATE NOT NULL,
			player_id TEXT NOT NULL,
			sola_level INTEGER NOT NULL DEFAULT 8,
			drop_count INTEGER NOT NULL DEFAULT 0,
			created_by_user_id BIGINT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ascension_records_date ON ascension_records(date)`,
		`CREATE INDEX IF NOT EXISTS idx_ascension_records_player_id ON ascension_records(player_id)`,
		`CREATE TABLE IF NOT EXISTS resonance_records (
			id BIGSERIAL PRIMARY KEY,
			date DATE NOT NULL,
			player_id TEXT NOT NULL,
			sola_level INTEGER NOT NULL DEFAULT 8,
			claim_count INTEGER NOT NULL DEFAULT 1,
			gold INTEGER NOT NULL DEFAULT 0,
			purple INTEGER NOT NULL DEFAULT 0,
			blue INTEGER NOT NULL DEFAULT 0,
			green INTEGER NOT NULL DEFAULT 0,
			created_by_user_id BIGINT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_resonance_records_date ON resonance_records(date)`,
		`CREATE INDEX IF NOT EXISTS idx_resonance_records_player_id ON resonance_records(player_id)`,
		`CREATE TABLE IF NOT EXISTS echo_main_records (
			id BIGSERIAL PRIMARY KEY,
			date DATE NOT NULL,
			player_id TEXT NOT NULL,
			sola_level INTEGER NOT NULL DEFAULT 8,
			c3_main_stat TEXT NOT NULL,
			c1_main_stat TEXT NOT NULL,
			tacet_domain TEXT NOT NULL,
			echo_set TEXT NOT NULL,
			created_by_user_id BIGINT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_echo_main_records_date ON echo_main_records(date)`,
		`CREATE INDEX IF NOT EXISTS idx_echo_main_records_player_id ON echo_main_records(player_id)`,
		`CREATE TABLE IF NOT EXISTS reward_events (
			id BIGSERIAL PRIMARY KEY,
			version TEXT NOT NULL,
			name TEXT NOT NULL,
			astrites INTEGER NOT NULL DEFAULT 0 CHECK (astrites >= 0),
			tuners INTEGER NOT NULL DEFAULT 0 CHECK (tuners >= 0),
			green INTEGER NOT NULL DEFAULT 0 CHECK (green >= 0),
			blue INTEGER NOT NULL DEFAULT 0 CHECK (blue >= 0),
			purple INTEGER NOT NULL DEFAULT 0 CHECK (purple >= 0),
			gold INTEGER NOT NULL DEFAULT 0 CHECK (gold >= 0),
			UNIQUE (version, name)
		)`,
		`ALTER TABLE reward_events ADD COLUMN IF NOT EXISTS seed_key TEXT UNIQUE`,
		`UPDATE reward_events AS existing SET seed_key = defaults.seed_key
			FROM (VALUES ('dream-wilds', '梦野寻奇'), ('second-solaris', '第二索拉：未名之梦')) AS defaults(seed_key, name)
			WHERE existing.version = '3.8' AND existing.name = defaults.name AND existing.seed_key IS NULL
				AND NOT EXISTS (SELECT 1 FROM reward_events WHERE seed_key = defaults.seed_key)`,
		`INSERT INTO reward_events (seed_key, version, name, astrites, tuners) VALUES
			('dream-wilds', '3.8', '梦野寻奇', 300, 400),
			('second-solaris', '3.8', '第二索拉：未名之梦', 1200, 100)
			ON CONFLICT DO NOTHING`,
		`CREATE TABLE IF NOT EXISTS event_reward_records (
			id BIGSERIAL PRIMARY KEY,
			event_id BIGINT NOT NULL REFERENCES reward_events(id),
			date DATE NOT NULL,
			player_id TEXT NOT NULL,
			duration_minutes INTEGER NOT NULL CHECK (duration_minutes > 0),
			astrites INTEGER NOT NULL CHECK (astrites >= 0),
			created_by_user_id BIGINT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_event_reward_records_event_id ON event_reward_records(event_id)`,
		`CREATE INDEX IF NOT EXISTS idx_event_reward_records_player_id ON event_reward_records(player_id)`,
	}

	for _, statement := range statements {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			return err
		}
	}

	if err := ensureTacetRecordSchema(ctx, database); err != nil {
		return err
	}
	if err := ensureCreatedByUserIDColumn(ctx, database, "tacet_records"); err != nil {
		return err
	}
	if err := ensureCreatedByUserIDColumn(ctx, database, "ascension_records"); err != nil {
		return err
	}
	if err := ensureCreatedByUserIDColumn(ctx, database, "resonance_records"); err != nil {
		return err
	}
	if err := ensureClaimCountColumn(ctx, database, "resonance_records"); err != nil {
		return err
	}
	if err := ensureCreatedByUserIDColumn(ctx, database, "echo_main_records"); err != nil {
		return err
	}

	return nil
}

func PrintSchemaSummary() {
	fmt.Println("表结构：")
	fmt.Println("- 表名: tacet_records")
	fmt.Println("- 字段: id, date, player_id, gold_tubes, purple_tubes, claim_count, sola_level, created_by_user_id, created_at")
	fmt.Println("- 表名: ascension_records")
	fmt.Println("- 字段: id, date, player_id, sola_level, drop_count, created_by_user_id, created_at")
	fmt.Println("- 表名: resonance_records")
	fmt.Println("- 字段: id, date, player_id, sola_level, claim_count, gold, purple, blue, green, created_by_user_id, created_at")
	fmt.Println("- 表名: echo_main_records")
	fmt.Println("- 字段: id, date, player_id, sola_level, c3_main_stat, c1_main_stat, tacet_domain, echo_set, created_by_user_id, created_at")
	fmt.Println("- 表名: reward_events, event_reward_records")
}
