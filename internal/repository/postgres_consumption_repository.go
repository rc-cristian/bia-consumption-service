package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/rc-cristian/bia-consumption-service/internal/domain"
)

type PostgresConsumptionRepository struct {
	db *sql.DB
}

func NewPostgresConsumptionRepository(db *sql.DB) *PostgresConsumptionRepository {
	return &PostgresConsumptionRepository{
		db: db,
	}
}

func (r *PostgresConsumptionRepository) GetConsumptionByPeriod(
	meterIDs []int,
	startDate time.Time,
	endDate time.Time,
	kindPeriod string,
) ([]domain.Consumption, error) {

	var periodExpression string

	switch kindPeriod {
	case "daily":
		periodExpression = "reading_date"
	case "weekly":
		periodExpression = "DATE_TRUNC('week', reading_date)"
	case "monthly":
		periodExpression = "DATE_TRUNC('month', reading_date)"
	default:
		return nil, fmt.Errorf("invalid kind_period")
	}

	placeholders := make([]string, len(meterIDs))
	args := make([]interface{}, len(meterIDs)+2)

	for i, id := range meterIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	args[len(meterIDs)] = startDate
	args[len(meterIDs)+1] = endDate

	query := fmt.Sprintf(`
		SELECT 
			meter_id,
			%s as period,
			SUM(active) as active,
			SUM(reactive_inductive) as reactive_inductive,
			SUM(reactive_capacitive) as reactive_capacitive,
			SUM(exported) as exported
		FROM consumptions
		WHERE meter_id IN (%s)
		AND reading_date BETWEEN $%d AND $%d
		GROUP BY meter_id, period
		ORDER BY period
	`, periodExpression, strings.Join(placeholders, ","), len(meterIDs)+1, len(meterIDs)+2)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.Consumption

	for rows.Next() {
		var c domain.Consumption
		var period time.Time

		err := rows.Scan(
			&c.MeterID,
			&period,
			&c.Active,
			&c.ReactiveInductive,
			&c.ReactiveCapacitive,
			&c.Exported,
		)
		if err != nil {
			return nil, err
		}

		c.ReadingDate = period
		results = append(results, c)
	}

	return results, nil
}
