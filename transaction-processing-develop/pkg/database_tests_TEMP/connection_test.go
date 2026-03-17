package database_tests_TEMP

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	//"github.com/stretchr/testify/mock"
)

func TestNew_InvalidDriver (t *testing.T)  {

	cfg := Config{
		Driver: "Invalid",
		DSN: "dummy",
	}

	_,err := New(cfg)

	if err == nil{
		t.Fatal("expected error for invalid driver")
	}
}

func TestNew_OpenError(t *testing.T) {

	// override openDB
	orig := openDB
	defer func() { openDB = orig }()

	openDB = func(driverName, dataSourceName string) (*sql.DB, error) {
		return nil, errors.New("open failed")
	}

	cfg := Config{
		Driver: DriverPostgres,
		DSN:    "dummy",
	}

	_, err := New(cfg)

	if err == nil {
		t.Fatal("expected open error")
	}
}

func TestNew_PingFailure(t *testing.T){

	db,mock,err := sqlmock.New(sqlmock.MonitorPingsOption(true))

	if err != nil{
		t.Fatalf("error creating mock: %v",err)
	}

	orig := openDB
	defer func() { openDB = orig}()

	openDB = func(driverName, dataSourceName string) (*sql.DB, error) {
		return db, nil
	}

	// expect ping to fail
	mock.ExpectPing().WillReturnError(errors.New("ping failed"))

	cfg := Config{
		Driver:     DriverPostgres,
		DSN:        "dummy",
		MaxOpenConns: 5,
		MaxIdleConns: 2,
		ConnMaxLifetime: time.Minute,
		ConnMaxIdleTime: time.Minute,
	}

	_, err = New(cfg)

	if err == nil{
		t.Fatalf("expected ping error")
	}
}

func TestNew_Success(t *testing.T) {

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error creating mock: %v", err)
	}

	orig := openDB
	defer func() { openDB = orig }()

	openDB = func(driverName, dataSourceName string) (*sql.DB, error) {
		return db, nil
	}

	mock.ExpectPing()

	cfg := Config{
		Driver:               DriverPostgres,
		DSN:                  "dummy",
		MaxOpenConns:         5,
		MaxIdleConns:         2,
		ConnMaxLifetime:      time.Minute,
		ConnMaxIdleTime:      time.Minute,
	}

	client, err := New(cfg)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client == nil {
		t.Fatal("expected client, got nil")
	}
}

func TestHealth(t *testing.T){

	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))

	if err != nil{
		t.Fatalf("mock error : %v",err)
	}

	client := &Client{db : db}

	mock.ExpectPing()

	err = client.Health(context.Background())

	if err != nil{
		t.Fatalf("unexpected error : %v",err)
	}
}


func TestHealth_Failure(t *testing.T) {

	db,mock,err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("mock error: %v", err)
	}

	client := &Client{db: db}

	mock.ExpectPing().WillReturnError(errors.New("fail"))

	err = client.Health(context.Background())

	if err == nil {
		t.Fatal("expected error")
	}
}

func TestClose(t *testing.T) {

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("mock error: %v", err)
	}

	mock.ExpectClose()

	client := &Client{db: db}

	err = client.Close()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDBGetter(t *testing.T) {

	db, _, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("mock error: %v", err)
	}

	client := &Client{db: db}

	if client.DB() != db {
		t.Fatal("DB getter returned wrong instance")
	}
}

