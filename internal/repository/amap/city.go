// Package amap reads the Gaode city_code table.
package amap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// ErrQuery marks a database failure.
var ErrQuery = errors.New("amap query")

// Cities looks up a county ad_code from a "省-市-区" name.
type Cities struct {
	db *sql.DB
}

// NewCities returns a reader. A nil db makes CountyAdCode report ErrQuery.
func NewCities(db *sql.DB) *Cities {
	return &Cities{db: db}
}

// CountyAdCode matches CityCode::getByCountyName.
// The city is the second segment and the county is the third. deep 2 is the city, deep 3 is the county.
func (c *Cities) CountyAdCode(ctx context.Context, areaName string) (string, error) {
	if c == nil || c.db == nil {
		return "", ErrQuery
	}
	parts := strings.Split(areaName, "-")
	cityName := ""
	countyName := ""
	if len(parts) > 1 {
		cityName = parts[1]
	}
	if len(parts) > 2 {
		countyName = parts[2]
	}
	if cityName == "" || countyName == "" {
		return "", nil
	}
	var cityCode string
	err := c.db.QueryRowContext(ctx, `
		SELECT ad_code FROM city_code
		WHERE name = ? AND deep = 2 AND deleted_at IS NULL
		LIMIT 1`, cityName).Scan(&cityCode)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrQuery, err)
	}
	if cityCode == "" {
		return "", nil
	}
	var adCode string
	err = c.db.QueryRowContext(ctx, `
		SELECT ad_code FROM city_code
		WHERE name = ? AND parent_code = ? AND deep = 3 AND deleted_at IS NULL
		LIMIT 1`, countyName, cityCode).Scan(&adCode)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrQuery, err)
	}
	return adCode, nil
}

// Lister loads city_code rows for the area cascade.
type Lister interface {
	List(ctx context.Context) ([]Row, error)
}

// Row is one city_code record used to build the area cascade.
type Row struct {
	Name       string
	AdCode     string
	ParentCode string
	Deep       int
}

// List returns every city_code row that is not soft-deleted, ordered by id.
// The PHP eager load has no ORDER BY; id order matches the usual InnoDB scan.
func (c *Cities) List(ctx context.Context) ([]Row, error) {
	if c == nil || c.db == nil {
		return nil, ErrQuery
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT name, ad_code, parent_code, deep
		FROM city_code
		WHERE deleted_at IS NULL
		ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrQuery, err)
	}
	defer rows.Close()
	var list []Row
	for rows.Next() {
		var row Row
		if err := rows.Scan(&row.Name, &row.AdCode, &row.ParentCode, &row.Deep); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrQuery, err)
		}
		list = append(list, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrQuery, err)
	}
	return list, nil
}

// Cascade builds the varlet three-level tree from CityCode::getAreaThreeLinkage.
// Provinces are deep 1. Each province and city has a children array.
// The third level has no children key, including when a deeper row exists.
func Cascade(rows []Row) []branch {
	children := map[string][]Row{}
	var provinces []Row
	for _, row := range rows {
		if row.Deep == 1 {
			provinces = append(provinces, row)
		}
		if row.ParentCode != "" {
			children[row.ParentCode] = append(children[row.ParentCode], row)
		}
	}
	out := make([]branch, 0, len(provinces))
	for _, province := range provinces {
		cities := make([]any, 0)
		for _, city := range children[province.AdCode] {
			counties := make([]any, 0)
			for _, county := range children[city.AdCode] {
				counties = append(counties, leaf{Text: county.Name})
			}
			cities = append(cities, branch{Text: city.Name, Children: counties})
		}
		out = append(out, branch{Text: province.Name, Children: cities})
	}
	return out
}

type branch struct {
	Text     string `json:"text"`
	Children []any  `json:"children"`
}

type leaf struct {
	Text string `json:"text"`
}
