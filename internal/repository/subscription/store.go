// Package subscription reads and writes the subscription MySQL database.
// Queries follow the Eloquent models: soft-deleted rows are hidden, and updates
// touch updated_at. The weather insert still uses city/city_code, which is what
// UserSubscriptionWeatherService writes when the user has no row yet.
package subscription

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrQuery marks a database failure. Callers map it to the PHP QueryException body.
var ErrQuery = errors.New("subscription query")

// Basic is one user_subscription row.
type Basic struct {
	ID                 int64
	IsShowWeather      int
	IsShowLotterySuper int
	IsShowLotteryUnion int
	IsShowGoldPrice    int
	IsShowNews         int
	CreatedAt          time.Time
	Found              bool
}

// Weather is the visible weather subscription.
type Weather struct {
	AreaName string
	AreaCode string
	NoticeAt string
	IsOpen   int
	Found    bool
}

// Gold is the visible gold-price subscription. Null prices stay null.
type Gold struct {
	Below    sql.NullString
	Above    sql.NullString
	NoticeAt string
	IsOpen   int
	Found    bool
}

// Lottery is a super or union subscription row.
type Lottery struct {
	NoticeAt  string
	IsOpen    int
	CreatedAt sql.NullTime
	Found     bool
}

// News is the news subscription flag.
type News struct {
	IsOpen int
	Found  bool
}

// WeatherWrite is the payload stored for weather.
type WeatherWrite struct {
	AreaName string
	AreaCode string
	NoticeAt string
	IsOpen   int
}

// GoldWrite is the payload stored for gold prices.
type GoldWrite struct {
	Below    sql.NullString
	Above    sql.NullString
	NoticeAt string
	IsOpen   int
}

// LotteryWrite is the payload stored for either lottery.
type LotteryWrite struct {
	NoticeAt string
	IsOpen   int
}

// Store is the subscription database.
type Store struct {
	db  *sql.DB
	now func() time.Time
}

// NewStore uses Shanghai time for updated_at, matching the PHP app timezone.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db, now: func() time.Time {
		loc, err := time.LoadLocation("Asia/Shanghai")
		if err != nil {
			loc = time.FixedZone("PRC", 8*60*60)
		}
		return time.Now().In(loc)
	}}
}

func (s *Store) Basic(ctx context.Context, qyUserID string) (Basic, error) {
	var row Basic
	err := s.db.QueryRowContext(ctx, `
		SELECT id, is_show_weather, is_show_lottery_super, is_show_lottery_union,
		       is_show_gold_price, is_show_news, created_at
		FROM user_subscription
		WHERE qy_user_id = ? AND deleted_at IS NULL
		LIMIT 1`, qyUserID).Scan(
		&row.ID, &row.IsShowWeather, &row.IsShowLotterySuper, &row.IsShowLotteryUnion,
		&row.IsShowGoldPrice, &row.IsShowNews, &row.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Basic{}, nil
	}
	if err != nil {
		return Basic{}, fmt.Errorf("%w: %v", ErrQuery, err)
	}
	row.Found = true
	return row, nil
}

func (s *Store) Weather(ctx context.Context, qyUserID string) (Weather, error) {
	var row Weather
	err := s.db.QueryRowContext(ctx, `
		SELECT area_name, area_code, notice_at, is_open
		FROM weather
		WHERE qy_user_id = ? AND deleted_at IS NULL
		LIMIT 1`, qyUserID).Scan(&row.AreaName, &row.AreaCode, &row.NoticeAt, &row.IsOpen)
	if errors.Is(err, sql.ErrNoRows) {
		return Weather{}, nil
	}
	if err != nil {
		return Weather{}, fmt.Errorf("%w: %v", ErrQuery, err)
	}
	row.Found = true
	return row, nil
}

func (s *Store) SaveWeather(ctx context.Context, qyUserID string, found bool, in WeatherWrite) error {
	if found {
		_, err := s.db.ExecContext(ctx, `
			UPDATE weather
			SET area_name = ?, area_code = ?, notice_at = ?, is_open = ?, updated_at = ?
			WHERE qy_user_id = ? AND deleted_at IS NULL`,
			in.AreaName, in.AreaCode, in.NoticeAt, in.IsOpen, s.now(), qyUserID)
		return wrap(err)
	}
	// PHP insertGetId writes city/city_code, not the columns the update and select use.
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO weather (qy_user_id, city, city_code, notice_at, is_open)
		VALUES (?, ?, ?, ?, ?)`,
		qyUserID, in.AreaName, in.AreaCode, in.NoticeAt, in.IsOpen)
	return wrap(err)
}

func (s *Store) Gold(ctx context.Context, qyUserID string) (Gold, error) {
	var row Gold
	err := s.db.QueryRowContext(ctx, `
		SELECT below_price, above_price, notice_at, is_open
		FROM gold_price
		WHERE qy_user_id = ? AND deleted_at IS NULL
		LIMIT 1`, qyUserID).Scan(&row.Below, &row.Above, &row.NoticeAt, &row.IsOpen)
	if errors.Is(err, sql.ErrNoRows) {
		return Gold{}, nil
	}
	if err != nil {
		return Gold{}, fmt.Errorf("%w: %v", ErrQuery, err)
	}
	row.Found = true
	return row, nil
}

func (s *Store) SaveGold(ctx context.Context, qyUserID string, found bool, in GoldWrite) error {
	if found {
		_, err := s.db.ExecContext(ctx, `
			UPDATE gold_price
			SET below_price = ?, above_price = ?, notice_at = ?, is_open = ?, updated_at = ?
			WHERE qy_user_id = ? AND deleted_at IS NULL`,
			in.Below, in.Above, in.NoticeAt, in.IsOpen, s.now(), qyUserID)
		return wrap(err)
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO gold_price (qy_user_id, below_price, above_price, notice_at, is_open)
		VALUES (?, ?, ?, ?, ?)`,
		qyUserID, in.Below, in.Above, in.NoticeAt, in.IsOpen)
	return wrap(err)
}

func (s *Store) LotterySuper(ctx context.Context, qyUserID string) (Lottery, error) {
	return s.lottery(ctx, "lottery_super", qyUserID)
}

func (s *Store) LotteryUnion(ctx context.Context, qyUserID string) (Lottery, error) {
	return s.lottery(ctx, "lottery_union", qyUserID)
}

func (s *Store) lottery(ctx context.Context, table, qyUserID string) (Lottery, error) {
	var row Lottery
	err := s.db.QueryRowContext(ctx, `
		SELECT notice_at, is_open, created_at
		FROM `+table+`
		WHERE qy_user_id = ? AND deleted_at IS NULL
		LIMIT 1`, qyUserID).Scan(&row.NoticeAt, &row.IsOpen, &row.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Lottery{}, nil
	}
	if err != nil {
		return Lottery{}, fmt.Errorf("%w: %v", ErrQuery, err)
	}
	row.Found = true
	return row, nil
}

func (s *Store) SaveLotterySuper(ctx context.Context, qyUserID string, found bool, in LotteryWrite) error {
	return s.saveLottery(ctx, "lottery_super", qyUserID, found, in)
}

func (s *Store) SaveLotteryUnion(ctx context.Context, qyUserID string, found bool, in LotteryWrite) error {
	return s.saveLottery(ctx, "lottery_union", qyUserID, found, in)
}

func (s *Store) saveLottery(ctx context.Context, table, qyUserID string, found bool, in LotteryWrite) error {
	if found {
		_, err := s.db.ExecContext(ctx, `
			UPDATE `+table+`
			SET notice_at = ?, is_open = ?, updated_at = ?
			WHERE qy_user_id = ? AND deleted_at IS NULL`,
			in.NoticeAt, in.IsOpen, s.now(), qyUserID)
		return wrap(err)
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO `+table+` (qy_user_id, notice_at, is_open)
		VALUES (?, ?, ?)`,
		qyUserID, in.NoticeAt, in.IsOpen)
	return wrap(err)
}

func (s *Store) News(ctx context.Context, qyUserID string) (News, error) {
	var row News
	err := s.db.QueryRowContext(ctx, `
		SELECT is_open FROM news
		WHERE qy_user_id = ? AND deleted_at IS NULL
		LIMIT 1`, qyUserID).Scan(&row.IsOpen)
	if errors.Is(err, sql.ErrNoRows) {
		return News{}, nil
	}
	if err != nil {
		return News{}, fmt.Errorf("%w: %v", ErrQuery, err)
	}
	row.Found = true
	return row, nil
}

func (s *Store) SaveNews(ctx context.Context, qyUserID string, found bool, isOpen int) error {
	if found {
		_, err := s.db.ExecContext(ctx, `
			UPDATE news SET is_open = ?, updated_at = ?
			WHERE qy_user_id = ? AND deleted_at IS NULL`,
			isOpen, s.now(), qyUserID)
		return wrap(err)
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO news (qy_user_id, is_open) VALUES (?, ?)`,
		qyUserID, isOpen)
	return wrap(err)
}

func wrap(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %v", ErrQuery, err)
}
