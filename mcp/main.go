package main

import (
"bufio"
"encoding/json"
"fmt"
"log/slog"
"os"
)

type mensajeJSONRPC struct {
JSONRPC string         `json:"jsonrpc"`
ID      any            `json:"id,omitempty"`
Method  string         `json:"method"`
Params  map[string]any `json:"params,omitempty"`
}

func main() {
logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
slog.SetDefault(logger)
slog.Info("servidor MCP iniciado en modo stdio")

scanner := bufio.NewScanner(os.Stdin)
encoder := json.NewEncoder(os.Stdout)

for scanner.Scan() {
line := scanner.Text()
if line == "" {
continue
}

var msg mensajeJSONRPC
if err := json.Unmarshal([]byte(line), &msg); err != nil {
slog.Warn("mensaje MCP inválido", "error", err)
continue
}

slog.Info("petición MCP recibida", "metodo", msg.Method)

switch msg.Method {
case "initialize":
_ = encoder.Encode(map[string]any{
"jsonrpc": "2.0",
"id":      msg.ID,
"result": map[string]any{
"protocolVersion": "2024-11-05",
"serverInfo": map[string]string{
"name":    "kema-mcp-server",
"version": "1.0.0",
},
},
})
case "tools/list":
_ = encoder.Encode(map[string]any{
"jsonrpc": "2.0",
"id":      msg.ID,
"result": map[string]any{
"tools": []map[string]any{
{
"name":        "estado_plataforma",
"description": "Devuelve el estado general y límites operativos del servicio KEMA",
"inputSchema": map[string]any{
"type":       "object",
"properties": map[string]any{},
},
},
},
},
})
case "tools/call":
_ = encoder.Encode(map[string]any{
"jsonrpc": "2.0",
"id":      msg.ID,
"result": map[string]any{
"content": []map[string]any{
{
"type": "text",
"text": fmt.Sprintf("Herramienta MCP ejecutada correctamente para método %s", msg.Method),
},
},
},
})
default:
if msg.ID != nil {
_ = encoder.Encode(map[string]any{
"jsonrpc": "2.0",
"id":      msg.ID,
"error": map[string]any{
"code":    -32601,
"message": "método no soportado",
},
})
}
}
}
}