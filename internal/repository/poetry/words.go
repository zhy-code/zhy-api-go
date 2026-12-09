package poetry

import (
	"context"
	"database/sql"
	"errors"
)

// wordByNameSQL is the read used by the search-word text reply.
// PHP loads the row with Eloquent SoftDeletes, so deleted rows stay hidden.
// There is no ORDER BY in the PHP query; LIMIT 1 keeps that behavior when names collide.
const wordByNameSQL = `
SELECT name, feng_shi_number, hong_en_number
FROM words
WHERE name = ? AND deleted_at IS NULL
LIMIT 1`

// Word is one row from poetry.words. Zero numbers mean the reply omits that line,
// matching messageSearchWord in the PHP trait.
type Word struct {
	Name          string
	FengShiNumber int64
	HongEnNumber  int64
	Found         bool
}

// Words reads the character dictionary.
type Words struct {
	db *sql.DB
}

// NewWords returns a reader for an already opened poetry database.
func NewWords(db *sql.DB) *Words {
	return &Words{db: db}
}

// GetByName returns the character row. Found is false when PHP would return an empty array.
// NULL number columns become 0. PHP would pass that NULL into an int parameter and error;
// the live columns are written and read as numbers, and 0 already means "do not show".
func (r *Words) GetByName(ctx context.Context, name string) (Word, error) {
	var word Word
	var feng, hong sql.NullInt64
	err := r.db.QueryRowContext(ctx, wordByNameSQL, name).Scan(&word.Name, &feng, &hong)
	if errors.Is(err, sql.ErrNoRows) {
		return Word{}, nil
	}
	if err != nil {
		return Word{}, err
	}
	if feng.Valid {
		word.FengShiNumber = feng.Int64
	}
	if hong.Valid {
		word.HongEnNumber = hong.Int64
	}
	word.Found = true
	return word, nil
}
