package architecture

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoSQLInCmd проверяет инверсию зависимостей: HTTP/GRPC-слой (cmd/**)
// не должен импортировать database/sql — доступ к данным только через порты.
func TestNoSQLInCmd(t *testing.T) {
	violations := scanImports("cmd", func(path string) bool {
		return path == "database/sql"
	})
	for _, v := range violations {
		t.Errorf("cmd слой не должен импортировать database/sql: %s", v)
	}
}

// TestNoCrossCmdImports проверяет изоляцию микросервисов: сервисы не
// импортируют друг друга.
func TestNoCrossCmdImports(t *testing.T) {
	violations := scanImports("cmd", func(path string) bool {
		return strings.HasPrefix(path, "github.com/MAMUER/project/cmd/") &&
			!strings.HasPrefix(path, "github.com/MAMUER/project/cmd/gateway/ports")
	})
	for _, v := range violations {
		t.Errorf("сервисы не должны импортировать друг друга: %s", v)
	}
}

// TestDomainDoesNotDependOnAdapters проверяет направление зависимостей:
// доменный слой не импортирует адаптеры инфраструктуры.
func TestDomainDoesNotDependOnAdapters(t *testing.T) {
	violations := scanImports("internal/domain", func(path string) bool {
		return strings.HasPrefix(path, "github.com/MAMUER/project/internal/repository/") ||
			strings.HasPrefix(path, "github.com/MAMUER/project/internal/db")
	})
	for _, v := range violations {
		t.Errorf("доменный слой не должен зависеть от адаптеров: %s", v)
	}
}

func scanImports(root string, forbidden func(string) bool) []string {
	var out []string
	fset := token.NewFileSet()
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return nil
		}
		for _, imp := range file.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if forbidden(p) {
				out = append(out, path+" -> "+p)
			}
		}
		return nil
	})
	return out
}
