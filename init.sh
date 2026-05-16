#!/usr/bin/env bash

# Salir inmediatamente si un comando falla
set -e

echo "Iniciando validación del entorno y estado del proyecto Go..."

# 1. Verificar que Go está instalado
if ! command -v go &> /dev/null; then
    echo "❌ Error: 'go' no está instalado o no está en el PATH."
    exit 1
fi

GO_VERSION=$(go version)
echo "✅ Go encontrado: $GO_VERSION"

# 2. Verificar dependencias del módulo
echo "📦 Verificando y limpiando dependencias del módulo (go mod tidy)..."
if ! go mod tidy; then
    echo "❌ Error: 'go mod tidy' falló."
    exit 1
fi

echo "🔍 Verificando integridad del módulo (go mod verify)..."
if ! go mod verify; then
    echo "❌ Error: 'go mod verify' falló."
    exit 1
fi
echo "✅ Dependencias verificadas correctamente."

# 3. Verificar que el código compila
echo "🔨 Compilando el proyecto..."
if ! go build ./...; then
    echo "❌ Error: La compilación falló."
    exit 1
fi
echo "✅ El proyecto compila correctamente."

# 4. (Opcional) Correr tests básicos si los hubiera
# echo "🧪 Corriendo pruebas unitarias..."
# if ! go test ./...; then
#     echo "❌ Error: Las pruebas fallaron."
#     exit 1
# fi
# echo "✅ Pruebas pasadas."

echo "========================================="
echo "🎉 ¡El entorno y el proyecto están listos!"
echo "========================================="

exit 0
