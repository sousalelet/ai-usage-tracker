# AI Usage Tracker

Controle de consumo de ferramentas de IA (Devin, Copilot, Bedrock). API em Go, DynamoDB no LocalStack e tela em Angular.

## Como rodar

```bash
docker compose up --build   # ou apenas: docker compose up
bash scripts/seed.sh        # em outro terminal (no Windows, use o Git Bash)

## Como usei IA

Já programo em Python e tenho base em APIs REST, Docker Compose e arquitetura em camadas. O que era novo para mim neste case foi a sintaxe e o ecossistema de **Go**, além de **DynamoDB (LocalStack)** e **Angular**.

Usei IA (Claude e Gemini) como apoio durante o desenvolvimento para acelerar a curva nessas tecnologias: montei um roteiro de estudo e uma implementação de referência como base, tirei dúvidas de sintaxe e revisei o código junto com a IA. A organização do repositório, a configuração do ambiente, a execução dos testes (`go test ./...` e `npm test`), a validação do fluxo completo (`docker compose up --build` e `scripts/seed.sh`) e os commits no GitHub foram feitos e verificados por mim na minha máquina.