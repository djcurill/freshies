package models

import (
	"database/sql"
	"errors"
	"fmt"
)

type Location struct {
	ID   int
	Name string
	Slug string
	Url  string
	Kind string
}

type LocationModel struct {
	DB *sql.DB
}

func NewResort(name, slug, url string) Location {
	return Location{
		Name: name,
		Slug: slug,
		Url:  url,
		Kind: "resort",
	}
}

// upsertLocation inserts or updates a location by slug and returns its ID.
func upsertLocation(ex executor, l Location) (int, error) {
	stmt := `insert into locations (name, slug, url, kind) values ($1, $2, $3, $4)
	on conflict (slug)
	do update set
		name = excluded.name,
		url = excluded.url,
		kind = excluded.kind
	returning id
	`
	var id int
	if err := ex.QueryRow(stmt, l.Name, l.Slug, l.Url, l.Kind).Scan(&id); err != nil {
		return 0, fmt.Errorf("upsert locations %q: %w", l.Slug, err)
	}
	return id, nil
}

func (lm *LocationModel) GetResorts() ([]Location, error) {
	stmt := `select id, name, slug, url from locations where kind='resort'`
	rows, err := lm.DB.Query(stmt)
	if err != nil {
		return nil, fmt.Errorf("query resorts: %w", err)
	}
	defer rows.Close()
	resorts := []Location{}
	for rows.Next() {
		var l Location
		err = rows.Scan(&l.ID, &l.Name, &l.Slug, &l.Url)
		if err != nil {
			return nil, fmt.Errorf("scan locations: %w", err)
		}
		resorts = append(resorts, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate locations: %w", err)
	}
	return resorts, nil
}

func (lm *LocationModel) GetResortBySlug(slug string) (Location, error) {
	stmt := `select id, name, slug, url from locations where kind='resort' and slug=$1`

	var l Location
	err := lm.DB.QueryRow(stmt, slug).Scan(&l.ID, &l.Name, &l.Slug, &l.Url)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Location{}, ErrLocationNotFound
		}
		return Location{}, err
	}

	return l, nil
}

func (lm *LocationModel) GetByID(id int) (Location, error) {
	stmt := `select id, name, slug, url, kind from locations where id=$1`

	var l Location
	err := lm.DB.QueryRow(stmt, id).Scan(&l.ID, &l.Name, &l.Slug, &l.Url, &l.Kind)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Location{}, ErrLocationNotFound
		}
		return Location{}, err
	}
	return l, nil
}

// Upsert inserts or updates a location by slug and returns its ID.
func (lm *LocationModel) Upsert(l Location) (int, error) {
	return upsertLocation(lm.DB, l)
}
