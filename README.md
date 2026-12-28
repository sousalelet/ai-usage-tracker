# AI Usage Tracker

Controle de consumo de ferramentas de IA (Devin, Copilot, Bedrock). API em Go, DynamoDB no LocalStack e tela em Angular.

## Como rodar

```bash
docker compose up --build   # ou apenas: docker compose up
bash scripts/seed.sh        # em outro terminal (no Windows, use o Git Bash)
```

Tela: http://localhost:4200 (teste com `dev-123`) · API: http://localhost:8080/health

## Testes

```bash
cd api && go mod tidy && go test ./...
cd frontend && npm ci && npm test -- --watch=false
```

## API

```bash
curl -i -X POST localhost:8080/events -H 'Content-Type: application/json' -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'
curl "localhost:8080/developers/dev-123/events?limit=2"      # paginação: &next_token=...
curl "localhost:8080/developers/dev-123/summary?month=2026-12"
```

Status: `201` criado, `400` inválido (todos os erros), `404` developer sem dados, `409` `event_id` repetido, `503` no `/health` sem banco.

## Modelagem (tabela `usage-events`)

| Item | pk | sk |
|---|---|---|
| Evento | `DEV#<developer_id>` | `EVT#<timestamp UTC com 9 casas>#<event_id>` |
| Trava de duplicidade | `ID#<event_id>` | `ID#<event_id>` |

- Eventos de uma pessoa ficam na mesma partição, ordenados por data: a listagem e o resumo são um `Query`, sem `Scan`.
- Mês: `begins_with(sk, "EVT#2026-12-")`. Recentes primeiro: `ScanIndexForward=false`.
- Trava e evento são gravados em uma transação, então o mesmo `event_id` nunca conta duas vezes.

## Decisões

- `net/http` da biblioteca padrão: as rotas são poucas.
- Somas em milionésimos inteiros para não acumular erro de ponto flutuante.
- Meses e datas em UTC.
- Mês sem uso de uma pessoa conhecida: `200` zerado e `last_activity: null`. Pessoa sem nenhum evento: `404`.
- `/api` via proxy (nginx no Docker, `ng serve` em desenvolvimento), sem CORS.
- LocalStack fixado em `4.14.0`: versões novas exigem token, o que quebraria o "um único comando". Essa versão não recebe mais atualizações; serve apenas para uso local.

## Limitações e próximos passos

- Sem autenticação: qualquer pessoa consulta qualquer developer.
- O resumo lê todos os eventos do mês; com muito volume, valeria manter totais pré-agregados.
- Faltam testes de integração com o LocalStack e documentação OpenAPI.
- O LocalStack não persiste dados entre reinícios.

## Como usei IA

Já programo em Python e tenho base em APIs REST, Docker Compose e arquitetura em camadas. O que era novo para mim neste case foi a sintaxe e o ecossistema de **Go**, além de **DynamoDB (LocalStack)** e **Angular**.

Usei IA (Claude e Gemini) como apoio durante o desenvolvimento para acelerar a curva nessas tecnologias: montei um roteiro de estudo e uma implementação de referência como base, tirei dúvidas de sintaxe e revisei o código junto com a IA. A organização do repositório, a configuração do ambiente, a execução dos testes (`go test ./...` e `npm test`), a validação do fluxo completo (`docker compose up --build` e `scripts/seed.sh`) e os commits no GitHub foram feitos e verificados por mim na minha máquina.
