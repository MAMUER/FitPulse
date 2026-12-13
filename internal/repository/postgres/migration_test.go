package postgres

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/MAMUER/project/internal/db"
	"github.com/MAMUER/project/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type _seqRows struct {
	cols  []string
	vals  []driver.Value
	exErr error
	done  bool
}
type _noRows struct {
	cols []string
	done bool
}

func (r *_noRows) Columns() []string { return r.cols }
func (r *_noRows) Next(_ []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	return io.EOF
}
func (r *_noRows) Close() error { return nil }
func noRows(cols ...string) driver.Rows {
	return &_noRowsColWrapper{rows: &_noRows{cols: cols}}
}

type _noRowsColWrapper struct {
	rows *_noRows
}

func (w *_noRowsColWrapper) Columns() []string              { return w.rows.Columns() }
func (w *_noRowsColWrapper) Next(dest []driver.Value) error { return w.rows.Next(dest) }
func (w *_noRowsColWrapper) Close() error                   { return w.rows.Close() }
func (w *_noRowsColWrapper) HasNextResultSet() bool         { return false }
func singleRow(col string, val driver.Value) *_seqRows {
	return &_seqRows{
		cols: []string{col},
		vals: []driver.Value{val},
	}
}
func (r *_seqRows) Next(dest []driver.Value) error {
	if len(r.vals) == 0 {
		return io.EOF
	}
	if r.done {
		return io.EOF
	}
	r.done = true
	if r.exErr != nil {
		return r.exErr
	}
	for i, v := range r.vals {
		if i < len(dest) {
			dest[i] = v
		}
	}
	return nil
}
func (r *_seqRows) Columns() []string { return r.cols }
func (r *_seqRows) Close() error      { return nil }

type _seqResult struct {
	qcRows driver.Rows
	qcErr  error
}
type _seqDrv struct{}

func (d *_seqDrv) Open(name string) (driver.Conn, error) {
	return nil, errors.New("use OpenConnector")
}
func (d *_seqDrv) OpenConnector(name string) (driver.Connector, error) {
	return &_seqCtor{}, nil
}

type _seqCtor struct{}

func (c *_seqCtor) Driver() driver.Driver { return &_seqDrv{} }
func (c *_seqCtor) Connect(ctx context.Context) (driver.Conn, error) {
	return &_seqC{}, nil
}

type _seqC struct {
	results []_seqResult
	idx     int
}

func (c *_seqC) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *_seqC) Close() error { return nil }
func (c *_seqC) Begin() (driver.Tx, error) {
	return nil, errors.New("not implemented")
}
func (c *_seqC) Exec(query string, args []driver.Value) (driver.Result, error) {
	return nil, errors.New("use ExecContext")
}
func (c *_seqC) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return nil, errors.New("not implemented")
}
func (c *_seqC) Ping(ctx context.Context) error        { return nil }
func (c *_seqC) PingContext(ctx context.Context) error { return nil }
func (c *_seqC) Query(query string, args []driver.Value) (driver.Rows, error) {
	return nil, errors.New("use QueryContext")
}
func (c *_seqC) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if c.idx >= len(c.results) {
		return nil, fmt.Errorf("unexpected query %q (no more expectations)", query)
	}
	r := c.results[c.idx]
	c.idx++
	if r.qcErr != nil {
		return nil, r.qcErr
	}
	if r.qcRows == nil {
		return noRows(), nil
	}
	return r.qcRows, nil
}
func (c *_seqC) CheckNamedValue(nv *driver.NamedValue) error { return nil }
func (c *_seqC) ResetSession(ctx context.Context) error      { return nil }
func (c *_seqC) IsValid() bool                               { return true }

type _connectorWithConn struct {
	name string
	conn driver.Conn
}

func (c *_connectorWithConn) Driver() driver.Driver { return &_seqDrv{} }
func (c *_connectorWithConn) Connect(ctx context.Context) (driver.Conn, error) {
	return c.conn, nil
}

var seqDriverCounter int

func init() {
	sql.Register("seq_test_driver", &_seqDrv{})
}
func newSeqDB(results ..._seqResult) *sql.DB {
	seqDriverCounter++
	name := fmt.Sprintf("seq_test_driver_%d", seqDriverCounter)
	sql.Register(name, &_seqDrv{})
	conn := &_seqC{results: results}
	ctor := &_connectorWithConn{conn: conn, name: name}
	return sql.OpenDB(ctor)
}

const testEncryptionKeyHex = "a0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

var defaultSetPgsodiumKeyID func(id int64)

func resetTestEnv(t *testing.T) {
	t.Helper()
	db.ResetTestEncryptionKey()
	db.ResetPgsodiumKeyID()
	db.ResetLastSetPgsodiumKeyIDForTest()
	_setPgsodiumKeyID = defaultSetPgsodiumKeyID
}
func installTestKeySetter(t *testing.T) {
	t.Helper()
	_setPgsodiumKeyID = db.SetPgsodiumKeyIDForTest
}
func newTestLogger(t *testing.T) *logger.Logger {
	t.Helper()
	return logger.New("test")
}
func TestMain(m *testing.M) {
	defaultSetPgsodiumKeyID = _setPgsodiumKeyID
	os.Exit(m.Run())
}
func TestValidatePiiTable(t *testing.T) {
	tests := []struct {
		name    string
		input   piiTable
		wantErr bool
		errMsg  string
	}{
		{name: "valid users single pair", input: piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}, wantErr: false},
		{name: "valid email_verifications", input: piiTable{name: "email_verifications", idCol: "id", pairs: []pair{{enc: "token_encrypted", plain: "token"}}}, wantErr: false},
		{name: "valid users all pairs", input: piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}, {enc: "full_name_encrypted", plain: "full_name"}, {enc: "nickname_encrypted", plain: "nickname"}}}, wantErr: false},
		{name: "disallowed table", input: piiTable{name: "secret_data", idCol: "id", pairs: []pair{{enc: "ssn_encrypted", plain: "ssn"}}}, wantErr: true, errMsg: `pii migration: table "secret_data" is not allowed`},
		{name: "disallowed id col", input: piiTable{name: "users", idCol: "uuid", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}, wantErr: true, errMsg: `pii migration: id column "uuid" is not allowed`},
		{name: "disallowed enc col", input: piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "phone_encrypted", plain: "phone"}}}, wantErr: true, errMsg: `pii migration: column "phone_encrypted"/"phone" is not allowed`},
		{name: "disallowed plain col", input: piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "phone"}}}, wantErr: true, errMsg: `pii migration: column "email_encrypted"/"phone" is not allowed`},
		{name: "disallowed ev id col", input: piiTable{name: "email_verifications", idCol: "user_id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}, wantErr: true, errMsg: `pii migration: id column "user_id" is not allowed`},
		{name: "disallowed nonce column", input: piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email", nonce: "phone_nonce"}}}, wantErr: true, errMsg: `pii migration: nonce column "phone_nonce" is not allowed for table "users"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePiiTable(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
func TestEnsurePgsodiumKey(t *testing.T) {
	t.Run("returns error when encryption key is empty", func(t *testing.T) {
		resetTestEnv(t)
		installTestKeySetter(t)
		defer resetTestEnv(t)
		ctx := context.Background()
		mockDB, _, err := sqlmock.New()
		require.NoError(t, err)
		defer func() {
			if cerr := mockDB.Close(); cerr != nil {
				t.Logf("mockDB.Close error: %v", cerr)
			}
		}()
		log := newTestLogger(t)
		err = ensurePgsodiumKey(ctx, mockDB, log)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "DB_ENCRYPTION_KEY not set")
		assert.Equal(t, int64(0), db.GetLastSetPgsodiumKeyIDForTest())
	})
	t.Run("returns nil and sets keyring ID when key already exists", func(t *testing.T) {
		resetTestEnv(t)
		db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
		installTestKeySetter(t)
		defer resetTestEnv(t)
		ctx := context.Background()
		mockDB := newSeqDB(
			_seqResult{qcRows: singleRow("id", int64(42))},
		)
		defer func() {
			if cerr := mockDB.Close(); cerr != nil {
				t.Logf("mockDB.Close error: %v", cerr)
			}
		}()
		log := newTestLogger(t)
		err := ensurePgsodiumKey(ctx, mockDB, log)
		assert.NoError(t, err)
		assert.Equal(t, int64(42), db.GetLastSetPgsodiumKeyIDForTest())
	})
	t.Run("imports key and sets keyring ID when not yet in keyring", func(t *testing.T) {
		resetTestEnv(t)
		db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
		installTestKeySetter(t)
		defer resetTestEnv(t)
		ctx := context.Background()
		mockDB := newSeqDB(
			_seqResult{qcRows: noRows("id")},
			_seqResult{qcRows: singleRow("id", int64(7))},
		)
		defer func() {
			if cerr := mockDB.Close(); cerr != nil {
				t.Logf("mockDB.Close error: %v", cerr)
			}
		}()
		log := newTestLogger(t)
		err := ensurePgsodiumKey(ctx, mockDB, log)
		assert.NoError(t, err)
		assert.Equal(t, int64(7), db.GetLastSetPgsodiumKeyIDForTest())
	})
	t.Run("returns error on unexpected query error for keyring lookup", func(t *testing.T) {
		resetTestEnv(t)
		db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
		installTestKeySetter(t)
		defer resetTestEnv(t)
		ctx := context.Background()
		mockDB := newSeqDB(
			_seqResult{qcErr: errors.New("connection lost")},
		)
		defer func() {
			if cerr := mockDB.Close(); cerr != nil {
				t.Logf("mockDB.Close error: %v", cerr)
			}
		}()
		log := newTestLogger(t)
		err := ensurePgsodiumKey(ctx, mockDB, log)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "query pgsodium key")
		assert.Equal(t, int64(0), db.GetLastSetPgsodiumKeyIDForTest())
	})
	t.Run("returns error when key import fails", func(t *testing.T) {
		resetTestEnv(t)
		db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
		installTestKeySetter(t)
		defer resetTestEnv(t)
		ctx := context.Background()
		mockDB := newSeqDB(
			_seqResult{qcRows: noRows("id")},
			_seqResult{qcErr: errors.New("import failed")},
		)
		defer func() {
			if cerr := mockDB.Close(); cerr != nil {
				t.Logf("mockDB.Close error: %v", cerr)
			}
		}()
		log := newTestLogger(t)
		err := ensurePgsodiumKey(ctx, mockDB, log)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "import pgsodium key")
		assert.Equal(t, int64(0), db.GetLastSetPgsodiumKeyIDForTest())
	})
}
func TestSetPgsodiumKeyIDForTest(t *testing.T) {
	db.ResetPgsodiumKeyID()
	db.ResetLastSetPgsodiumKeyIDForTest()
	defer db.ResetPgsodiumKeyID()
	defer db.ResetLastSetPgsodiumKeyIDForTest()
	db.SetPgsodiumKeyIDForTest(55)
	assert.Equal(t, int64(55), db.PgsodiumKeyID())
	assert.Equal(t, int64(55), db.GetLastSetPgsodiumKeyIDForTest())
	db.SetPgsodiumKeyIDForTest(0)
	assert.Equal(t, int64(55), db.PgsodiumKeyID())
	assert.Equal(t, int64(0), db.GetLastSetPgsodiumKeyIDForTest())
	db.SetPgsodiumKeyIDForTest(-1)
	assert.Equal(t, int64(55), db.PgsodiumKeyID())
	assert.Equal(t, int64(-1), db.GetLastSetPgsodiumKeyIDForTest())
	db.ResetLastSetPgsodiumKeyIDForTest()
	assert.Equal(t, int64(0), db.GetLastSetPgsodiumKeyIDForTest())
}
func TestBuildUsersBackfillQuery(t *testing.T) {
	query := buildUsersBackfillQuery(99)
	assert.Contains(t, query, "UPDATE users SET")
	assert.Contains(t, query, "email_encrypted = pgsodium.crypto_aead_det_encrypt(email::text, '', 99)")
	assert.Contains(t, query, "email_hash = encode(digest(lower(email), 'sha256'), 'hex')")
	assert.Contains(t, query, "full_name_encrypted = pgsodium.crypto_aead_det_encrypt(full_name::text, '', 99)")
	assert.Contains(t, query, "full_name_hash = encode(digest(lower(full_name), 'sha256'), 'hex')")
	assert.Contains(t, query, "nickname_encrypted = pgsodium.crypto_aead_det_encrypt(nickname::text, '', 99)")
	assert.Contains(t, query, "nickname_hash = encode(digest(lower(nickname), 'sha256'), 'hex')")
	assert.Contains(t, query, "WHERE email_encrypted IS NULL")
}
func TestBuildEmailVerificationsBackfillQuery(t *testing.T) {
	query := buildEmailVerificationsBackfillQuery(5)
	assert.Contains(t, query, "UPDATE email_verifications SET")
	assert.Contains(t, query, "email_encrypted = pgsodium.crypto_aead_det_encrypt(email::text, '', 5)")
	assert.Contains(t, query, "token_encrypted = pgsodium.crypto_aead_det_encrypt(token::text, '', 5)")
	assert.Contains(t, query, "WHERE email_encrypted IS NULL")
}
func TestBackfillEncryptedPII_SkipsWhenKeyEmpty(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if cerr := mockDB.Close(); cerr != nil {
			t.Logf("mockDB.Close error: %v", cerr)
		}
	}()
	log := newTestLogger(t)
	backfillEncryptedPII(ctx, mockDB, log)
}
func TestBackfillEncryptedPII_SkipsWhenKeyIDZero(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	defer resetTestEnv(t)
	ctx := context.Background()
	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if cerr := mockDB.Close(); cerr != nil {
			t.Logf("mockDB.Close error: %v", cerr)
		}
	}()
	log := newTestLogger(t)
	backfillEncryptedPII(ctx, mockDB, log)
}

var usersBackfillPattern = `^UPDATE users SET email_encrypted = pgsodium\.crypto_aead_det_encrypt\(email::text, '', \d+\), email_hash = encode\(digest\(lower\(email\), 'sha256'\), 'hex'\), full_name_encrypted = pgsodium\.crypto_aead_det_encrypt\(full_name::text, '', \d+\), full_name_hash = encode\(digest\(lower\(full_name\), 'sha256'\), 'hex'\), nickname_encrypted = pgsodium\.crypto_aead_det_encrypt\(nickname::text, '', \d+\), nickname_hash = encode\(digest\(lower\(nickname\), 'sha256'\), 'hex'\)\s+WHERE email_encrypted IS NULL$`
var evBackfillPattern = `^UPDATE email_verifications SET email_encrypted = pgsodium\.crypto_aead_det_encrypt\(email::text, '', \d+\), token_encrypted = pgsodium\.crypto_aead_det_encrypt\(token::text, '', \d+\)\s+WHERE email_encrypted IS NULL$`

func expectColumnListing(mock sqlmock.Sqlmock, table string, columns ...string) {
	rows := sqlmock.NewRows([]string{"column_name"})
	for _, column := range columns {
		rows.AddRow(column)
	}
	mock.ExpectQuery("SELECT column_name FROM information_schema.columns").
		WithArgs(table).
		WillReturnRows(rows)
}
func TestBackfillEncryptedPII_SkipsWhenLegacyColumnsMissing(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	db.SetPgsodiumKeyID(11)
	defer resetTestEnv(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	expectColumnListing(mock, "users", "id", "email_encrypted")
	expectColumnListing(mock, "email_verifications", "id", "email_encrypted")
	backfillEncryptedPII(context.Background(), mockDB, newTestLogger(t))
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestBackfillEncryptedPII_ExecutesQueries(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	db.SetPgsodiumKeyID(11)
	defer resetTestEnv(t)
	ctx := context.Background()
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if cerr := mockDB.Close(); cerr != nil {
			t.Logf("mockDB.Close error: %v", cerr)
		}
	}()
	expectColumnListing(mock, "users", "email", "email_encrypted", "email_hash", "full_name", "full_name_encrypted", "full_name_hash", "nickname", "nickname_encrypted", "nickname_hash")
	mock.ExpectExec(usersBackfillPattern).WillReturnResult(sqlmock.NewResult(0, 3))
	expectColumnListing(mock, "email_verifications", "email", "email_encrypted", "email_hash", "token", "token_encrypted")
	mock.ExpectExec(evBackfillPattern).WillReturnResult(sqlmock.NewResult(0, 1))
	log := newTestLogger(t)
	backfillEncryptedPII(ctx, mockDB, log)
	assert.NoError(t, mock.ExpectationsWereMet())
}
func TestBackfillEncryptedPII_HandlesExecError(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	db.SetPgsodiumKeyID(11)
	defer resetTestEnv(t)
	ctx := context.Background()
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if cerr := mockDB.Close(); cerr != nil {
			t.Logf("mockDB.Close error: %v", cerr)
		}
	}()
	expectColumnListing(mock, "users", "email", "email_encrypted", "email_hash", "full_name", "full_name_encrypted", "full_name_hash", "nickname", "nickname_encrypted", "nickname_hash")
	mock.ExpectExec(usersBackfillPattern).WillReturnError(errors.New("query failed"))
	expectColumnListing(mock, "email_verifications", "email", "email_encrypted", "email_hash", "token", "token_encrypted")
	mock.ExpectExec(evBackfillPattern).WillReturnResult(sqlmock.NewResult(0, 0))
	log := newTestLogger(t)
	assert.NotPanics(t, func() {
		backfillEncryptedPII(ctx, mockDB, log)
	})
	assert.NoError(t, mock.ExpectationsWereMet())
}
func TestBackfillEncryptedPII_RowsAffectedError(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	db.SetPgsodiumKeyID(11)
	defer resetTestEnv(t)
	ctx := context.Background()
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if cerr := mockDB.Close(); cerr != nil {
			t.Logf("mockDB.Close error: %v", cerr)
		}
	}()
	expectColumnListing(mock, "users", "email", "email_encrypted", "email_hash", "full_name", "full_name_encrypted", "full_name_hash", "nickname", "nickname_encrypted", "nickname_hash")
	mock.ExpectExec(usersBackfillPattern).WillReturnResult(sqlmock.NewErrorResult(errors.New("rows affected error")))
	expectColumnListing(mock, "email_verifications", "email", "email_encrypted", "email_hash", "token", "token_encrypted")
	mock.ExpectExec(evBackfillPattern).WillReturnResult(sqlmock.NewResult(0, 0))
	log := newTestLogger(t)
	assert.NotPanics(t, func() {
		backfillEncryptedPII(ctx, mockDB, log)
	})
	assert.NoError(t, mock.ExpectationsWereMet())
}
func TestBackfillEncryptedPII_EmailVerificationsError(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	db.SetPgsodiumKeyID(11)
	defer resetTestEnv(t)
	ctx := context.Background()
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if cerr := mockDB.Close(); cerr != nil {
			t.Logf("mockDB.Close error: %v", cerr)
		}
	}()
	expectColumnListing(mock, "users", "email", "email_encrypted", "email_hash", "full_name", "full_name_encrypted", "full_name_hash", "nickname", "nickname_encrypted", "nickname_hash")
	mock.ExpectExec(usersBackfillPattern).WillReturnResult(sqlmock.NewResult(0, 1))
	expectColumnListing(mock, "email_verifications", "email", "email_encrypted", "email_hash", "token", "token_encrypted")
	mock.ExpectExec(evBackfillPattern).WillReturnError(errors.New("ev failed"))
	log := newTestLogger(t)
	assert.NotPanics(t, func() {
		backfillEncryptedPII(ctx, mockDB, log)
	})
	assert.NoError(t, mock.ExpectationsWereMet())
}
func TestReencryptPIIFromPgcrypto_SkipsWhenKeyEmpty(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if cerr := mockDB.Close(); cerr != nil {
			t.Logf("mockDB.Close error: %v", cerr)
		}
	}()
	log := newTestLogger(t)
	reencryptPIIFromPgcrypto(ctx, mockDB, log)
}
func TestReencryptPIIFromPgcrypto_SkipsWhenKeyIDZero(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	defer resetTestEnv(t)
	ctx := context.Background()
	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if cerr := mockDB.Close(); cerr != nil {
			t.Logf("mockDB.Close error: %v", cerr)
		}
	}()
	log := newTestLogger(t)
	reencryptPIIFromPgcrypto(ctx, mockDB, log)
}
func TestReencryptPIIFromPgcrypto_Executes(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	db.SetPgsodiumKeyID(3)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	mock.ExpectQuery("SELECT").WillReturnError(errors.New("skip"))
	reencryptPIIFromPgcrypto(ctx, mockDB, log)
	_ = mock
}
func TestMigrateTablePII_InvalidTable(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	tbl := piiTable{name: "nonexistent_table", idCol: "id", pairs: []pair{{enc: "col_encrypted", plain: "col"}}}
	migrateTablePII(ctx, mockDB, log, tbl, "key", 1)
}
func TestMigrateTablePII_QueryError(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	tbl := piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}
	mock.ExpectQuery("SELECT").WillReturnError(assert.AnError)
	migrateTablePII(ctx, mockDB, log, tbl, "key", 1)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestMigrateTablePII_Success(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	tbl := piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}
	mock.ExpectQuery("SELECT").
		WithArgs().
		WillReturnRows(sqlmock.NewRows([]string{"id", "email_encrypted"}).
			AddRow("1", "encrypted1").
			AddRow("2", "encrypted2"))
	mock.ExpectQuery("SELECT pgp_sym_decrypt").
		WillReturnRows(sqlmock.NewRows([]string{"pgp_sym_decrypt"}).
			AddRow("decrypted1").
			AddRow("decrypted2"))
	mock.ExpectExec("UPDATE users SET").
		WillReturnResult(sqlmock.NewResult(0, 1))
	migrateTablePII(ctx, mockDB, log, tbl, "key", 1)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestMigratePIIRow_Success(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	tbl := piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}
	migCtx := piiMigrationContext{
		database: mockDB,
		log:      log,
		t:        tbl,
		key:      "test-key",
		id:       1,
	}
	mock.ExpectQuery("SELECT convert_from").
		WillReturnRows(sqlmock.NewRows([]string{"convert_from"}))
	mock.ExpectQuery("SELECT pgp_sym_decrypt").
		WillReturnRows(sqlmock.NewRows([]string{"pgp_sym_decrypt"}).AddRow("decrypted-value"))
	mock.ExpectExec("UPDATE users SET").
		WillReturnResult(sqlmock.NewResult(0, 1))
	result := migratePIIRow(ctx, migCtx, "1", []interface{}{"1", "encrypted-value"})
	assert.True(t, result)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestMigratePIIRow_False(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	tbl := piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}
	migCtx := piiMigrationContext{
		database: mockDB,
		log:      log,
		t:        tbl,
		key:      "key",
		id:       1,
	}
	mock.ExpectQuery("SELECT convert_from").
		WillReturnRows(sqlmock.NewRows([]string{"convert_from"}))
	result := migratePIIRow(ctx, migCtx, "1", []interface{}{"1", "encrypted"})
	assert.False(t, result)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestMigrateTablePII_ScanError(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	tbl := piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}
	mock.ExpectQuery("SELECT").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("1"))
	migrateTablePII(ctx, mockDB, log, tbl, "key", 1)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestMigrateTablePII_RowErrAfterIteration(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	tbl := piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}
	// Setup query that returns rows, then has an error after iteration
	mock.ExpectQuery("SELECT").
		WillReturnRows(sqlmock.NewRows([]string{"id", "email_encrypted"}).
			AddRow("1", "encrypted1").
			RowError(0, errors.New("iter boom")))
	migrateTablePII(ctx, mockDB, log, tbl, "key", 1)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestMigratePIIRow_AlreadyPgsodium(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	tbl := piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}
	migCtx := piiMigrationContext{
		database: mockDB,
		log:      log,
		t:        tbl,
		key:      "key",
		id:       1,
	}
	mock.ExpectQuery("SELECT convert_from").
		WillReturnRows(sqlmock.NewRows([]string{"convert_from"}).AddRow("probe"))
	result := migratePIIRow(ctx, migCtx, "1", []interface{}{"1", "encrypted"})
	assert.False(t, result)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestMigratePIIRow_NoPairs(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	tbl := piiTable{name: "users", idCol: "id", pairs: []pair{}}
	migCtx := piiMigrationContext{
		database: mockDB,
		log:      log,
		t:        tbl,
		key:      "key",
		id:       1,
	}
	result := migratePIIRow(ctx, migCtx, "1", []interface{}{"1", "encrypted"})
	assert.False(t, result)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestMigratePIIRow_ExecError(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	tbl := piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}
	migCtx := piiMigrationContext{
		database: mockDB,
		log:      log,
		t:        tbl,
		key:      "key",
		id:       1,
	}
	mock.ExpectQuery("SELECT convert_from").
		WillReturnRows(sqlmock.NewRows([]string{"convert_from"}))
	mock.ExpectQuery("SELECT pgp_sym_decrypt").
		WillReturnRows(sqlmock.NewRows([]string{"pgp_sym_decrypt"}).AddRow("decrypted-value"))
	mock.ExpectExec("UPDATE users SET").
		WillReturnError(errors.New("exec boom"))
	result := migratePIIRow(ctx, migCtx, "1", []interface{}{"1", "encrypted-value"})
	assert.False(t, result)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestEnsurePgsodiumKey_Exported(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	installTestKeySetter(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	mockDB := newSeqDB(
		_seqResult{qcRows: singleRow("id", int64(42))},
	)
	defer func() {
		if cerr := mockDB.Close(); cerr != nil {
			t.Logf("mockDB.Close error: %v", cerr)
		}
	}()
	log := newTestLogger(t)
	err := EnsurePgsodiumKey(ctx, mockDB, log)
	assert.NoError(t, err)
}
func TestReencryptPIIFromPgcrypto_Exported(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	db.SetPgsodiumKeyID(3)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = mockDB.Close() }()
	mock.ExpectQuery("SELECT").WillReturnError(errors.New("skip"))
	ReencryptPIIFromPgcrypto(ctx, mockDB, log)
	_ = mock
}
func TestBackfillEncryptedPII_Exported(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if cerr := mockDB.Close(); cerr != nil {
			t.Logf("mockDB.Close error: %v", cerr)
		}
	}()
	log := newTestLogger(t)
	BackfillEncryptedPII(ctx, mockDB, log)
}
func TestPiiRowIsPgsodium_NonceDecrypt(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	db.SetPgsodiumKeyID(1)
	defer db.ResetPgsodiumKeyID()
	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = database.Close() }()
	pairs := []pair{{enc: "email_encrypted", plain: "email", nonce: "email_nonce"}}
	rowVals := []interface{}{"1", "enc-val", "nonce-val"}
	mock.ExpectQuery("SELECT convert_from.*crypto_aead_det_decrypt").
		WillReturnError(assert.AnError)
	mock.ExpectQuery("SELECT convert_from.*crypto_aead_aegis256_decrypt").
		WillReturnRows(sqlmock.NewRows([]string{"convert_from"}).AddRow("probe"))
	result := piiRowIsPgsodium(ctx, database, 1, pairs, rowVals)
	assert.True(t, result)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestDecryptPIIRow_NonUTF8Payload(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	log := newTestLogger(t)
	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = database.Close() }()
	tbl := piiTable{name: "users", idCol: "id", pairs: []pair{{enc: "email_encrypted", plain: "email"}}}
	rowVals := []interface{}{"1", "enc-val"}
	mock.ExpectQuery("SELECT pgp_sym_decrypt").
		WillReturnError(errors.New("invalid byte sequence for encoding \"UTF8\""))
	_, ok := decryptPIIRow(ctx, database, log, tbl, "key", rowVals)
	assert.False(t, ok)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestBackfillEncryptedPII_TableHasColumnsError_Users(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	db.SetPgsodiumKeyID(11)
	defer resetTestEnv(t)
	ctx := context.Background()
	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = database.Close() }()
	mock.ExpectQuery("SELECT column_name FROM information_schema.columns").
		WillReturnError(assert.AnError)
	mock.ExpectQuery("SELECT column_name FROM information_schema.columns").
		WillReturnRows(sqlmock.NewRows([]string{"column_name"}))
	log := newTestLogger(t)
	assert.NotPanics(t, func() {
		backfillEncryptedPII(ctx, database, log)
	})
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestBackfillEncryptedPII_TableHasColumnsError_EmailVerifications(t *testing.T) {
	resetTestEnv(t)
	db.SetTestEncryptionKey([]byte(testEncryptionKeyHex))
	db.SetPgsodiumKeyID(11)
	defer resetTestEnv(t)
	ctx := context.Background()
	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = database.Close() }()
	mock.ExpectQuery("SELECT column_name FROM information_schema.columns").
		WillReturnRows(sqlmock.NewRows([]string{"column_name"}))
	mock.ExpectQuery("SELECT column_name FROM information_schema.columns").
		WillReturnError(assert.AnError)
	log := newTestLogger(t)
	assert.NotPanics(t, func() {
		backfillEncryptedPII(ctx, database, log)
	})
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestTableHasColumns_ScanError(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = database.Close() }()
	mock.ExpectQuery("SELECT column_name FROM information_schema.columns").
		WillReturnRows(sqlmock.NewRows([]string{"column_name"}).AddRow(nil))
	_, err = tableHasColumns(ctx, database, "users", []string{"id"})
	assert.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestTableHasColumns_RowsErr(t *testing.T) {
	resetTestEnv(t)
	defer resetTestEnv(t)
	ctx := context.Background()
	database, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = database.Close() }()
	mock.ExpectQuery("SELECT column_name FROM information_schema.columns").
		WillReturnRows(sqlmock.NewRows([]string{"column_name"}).
			AddRow("dummy").
			RowError(0, assert.AnError))
	_, err = tableHasColumns(ctx, database, "users", []string{"id"})
	assert.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
