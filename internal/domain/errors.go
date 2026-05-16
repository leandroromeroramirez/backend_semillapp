package domain

import "errors"

// ErrNotFound se lanza cuando el recurso solicitado no existe en la base de datos.
var ErrNotFound = errors.New("resource not found")

// ErrUnauthorized se lanza cuando el usuario no tiene permisos para acceder al recurso.
var ErrUnauthorized = errors.New("unauthorized access")

// ErrConflict se lanza cuando la operación viola alguna restricción única o de negocio.
var ErrConflict = errors.New("resource conflict")
