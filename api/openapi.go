package api

// openAPISpec is the OpenAPI 3.0 spec for the loadforge-ai service.
const openAPISpec = `{
  "openapi": "3.0.3",
  "info": {
    "title": "LoadForge AI",
    "description": "AI-powered scenario graph generator for LoadForge load testing platform.",
    "version": "1.0.0"
  },
  "servers": [
    { "url": "http://localhost:8089", "description": "Local dev" }
  ],
  "paths": {
    "/api/generate": {
      "post": {
        "summary": "Generate or refine a scenario graph",
        "description": "Generates a LoadForge scenario graph from a natural-language prompt. Optionally fetches a Swagger spec to resolve exact API endpoints. If currentGraph is provided, the model refines the existing graph instead of creating a new one.",
        "operationId": "generateGraph",
        "security": [{ "bearerAuth": [] }],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": { "$ref": "#/components/schemas/GenerateRequest" },
              "examples": {
                "simple": {
                  "summary": "Simple generation",
                  "value": {
                    "prompt": "Создать пользователя, деактивировать его, затем активировать и создать заказ",
                    "swaggerUrl": "http://localhost:9000/openapi.json"
                  }
                },
                "refine": {
                  "summary": "Refine existing graph",
                  "value": {
                    "prompt": "Добавь паузу 1 секунду между созданием пользователя и деактивацией",
                    "swaggerUrl": "http://localhost:9000/openapi.json",
                    "currentGraph": {}
                  }
                }
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "Generated graph",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/GenerateResponse" }
              }
            }
          },
          "400": {
            "description": "Missing or invalid request body",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/ErrorResponse" }
              }
            }
          },
          "401": {
            "description": "Missing Authorization header",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/ErrorResponse" }
              }
            }
          },
          "422": {
            "description": "AI failed to produce a valid graph after retries",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/ErrorResponse" }
              }
            }
          }
        }
      }
    }
  },
  "components": {
    "securitySchemes": {
      "bearerAuth": {
        "type": "http",
        "scheme": "bearer",
        "bearerFormat": "JWT"
      }
    },
    "schemas": {
      "GenerateRequest": {
        "type": "object",
        "required": ["prompt"],
        "properties": {
          "prompt": {
            "type": "string",
            "description": "Natural-language description of the scenario to generate.",
            "example": "Создать пользователя, деактивировать его, активировать, затем оформить заказ"
          },
          "swaggerUrl": {
            "type": "string",
            "format": "uri",
            "description": "URL to an OpenAPI/Swagger spec. The service fetches it and injects matching endpoints into the LLM context so the AI uses exact paths.",
            "example": "http://localhost:9000/openapi.json"
          },
          "currentGraph": {
            "type": "object",
            "description": "Existing scenario graph to refine. When provided the AI modifies it instead of generating from scratch.",
            "nullable": true
          }
        }
      },
      "GenerateResponse": {
        "type": "object",
        "properties": {
          "graph": {
            "type": "object",
            "description": "Generated LoadForge scenario graph (DAG).",
            "properties": {
              "startNodeId": { "type": "integer", "example": 1 },
              "terminalNodeIds": {
                "type": "array",
                "items": { "type": "integer" },
                "example": [7, 8]
              },
              "nodes": {
                "type": "object",
                "additionalProperties": { "$ref": "#/components/schemas/Node" }
              },
              "edges": {
                "type": "array",
                "items": { "$ref": "#/components/schemas/Edge" }
              }
            }
          }
        }
      },
      "Node": {
        "type": "object",
        "properties": {
          "id": { "type": "integer" },
          "type": {
            "type": "string",
            "enum": ["START", "HTTP", "DELAY", "CHECK", "GENERATE", "TERMINAL"]
          },
          "name": { "type": "string" },
          "config": { "type": "object" },
          "extract": { "type": "array", "items": { "type": "object" } },
          "generate": { "type": "array", "items": { "type": "object" } },
          "checks": { "type": "array", "items": { "type": "object" } },
          "thinkTimeMs": { "type": "integer" }
        }
      },
      "Edge": {
        "type": "object",
        "properties": {
          "from": { "type": "integer" },
          "to": { "type": "integer" },
          "weight": { "type": "number", "format": "double" },
          "condition": {
            "type": "string",
            "enum": ["ANY", "PASS", "FAIL"]
          }
        }
      },
      "ErrorResponse": {
        "type": "object",
        "properties": {
          "error": { "type": "string" }
        }
      }
    }
  }
}`

const swaggerUIHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8"/>
  <title>LoadForge AI — API Docs</title>
  <meta name="viewport" content="width=device-width, initial-scale=1"/>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"/>
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>
  SwaggerUIBundle({
    url: "/openapi.json",
    dom_id: "#swagger-ui",
    presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
    layout: "BaseLayout",
    deepLinking: true,
    persistAuthorization: true,
  });
</script>
</body>
</html>`
