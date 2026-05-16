package storage

import (
	"context"
	"testing"
)

func TestNewPostgresDB_EmptyURL(t *testing.T) {
	ctx := context.Background()
	_, err := NewPostgresDB(ctx, "")
	if err == nil {
		t.Error("se esperaba un error al proveer una URL vacía")
	}
}

func TestNewPostgresDB_InvalidURL(t *testing.T) {
	ctx := context.Background()
	// Una URL que no sea un string de conexión válido
	_, err := NewPostgresDB(ctx, "invalid-url")
	if err == nil {
		t.Error("se esperaba un error al parsear una URL inválida")
	}
}

// Nota: Testear Ping fallido requiere levantar una DB real o simular un puerto cerrado,
// lo cual está fuera del scope de tests unitarios puros sin Docker. Para fines de este test,
// verificamos que la ausencia de URL no haga panic y retorne error limpiamente.
