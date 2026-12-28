# AI Usage Tracker

Aplicação local para registrar e consultar o consumo de Devin, Copilot e Bedrock.

## 1. Iniciar

Na raiz do projeto, execute:

```bash
docker compose up --build
```

Mantenha esse terminal aberto enquanto usar a aplicação. Para executar em segundo plano, use `docker compose up --build -d`.

| Serviço | Endereço |
|---|---|
| Aplicação web | http://localhost:4200 |
| API | http://localhost:8080 |
| Verificação da API | http://localhost:8080/health |
| LocalStack | http://localhost:4566 |

O endereço do LocalStack é um endpoint de serviço, não uma página web.

## 2. Dados de demonstração

O Compose carrega automaticamente os dados de demonstração quando a API estiver saudável. Não é necessário executar outro comando. Os dados incluem os desenvolvedores `dev-ADRIANO`, `dev-MARIA` e `dev-CARLOS`.

Ao executar `docker compose down`, os dados do LocalStack são apagados; ao subir novamente, o Compose os carrega outra vez. Eventos já existentes são ignorados pelo script de seed.

## 3. Consultar na aplicação

- Como exemplo criei personas como dev-ADRIANO, dev-MARIA, dev-CARLOS para simulação de consultas. 

1. Abra http://localhost:4200.
2. Informe `dev-ADRIANO` (os IDs diferenciam maiúsculas de minúsculas).
3. Selecione o mês UTC atual.
4. Clique em **Consultar**.

## 4. Consultar pela API

Para consultar eventos e resumo:

```bash
curl -i http://localhost:8080/health
curl -i "http://localhost:8080/developers/dev-ADRIANO/events?limit=10"
curl -i "http://localhost:8080/developers/dev-ADRIANO/summary?month=$(date -u +%Y-%m)"
```

Também é possível executar essas consultas e alguns exemplos inválidos pelo script:

```bash
./scripts/consultas.sh dev-ADRIANO
```

Rotas disponíveis:

- `POST /events`: registra um evento.
- `GET /developers/{id}/events`: lista eventos. Aceita `limit` de 1 a 100 e `next_token` para continuar a paginação.
- `GET /developers/{id}/summary?month=YYYY-MM`: consulta o resumo mensal.
- `GET /health`: verifica se a API consegue acessar o banco.

## 5. Executar testes

```bash
(cd api && go test ./...)
(cd frontend && npm ci && npm test -- --watch=false --browsers=ChromeHeadless)
```

## Encerrar

Pressione `Ctrl+C` no terminal em que o Compose está rodando ou execute:

```bash
docker compose down
```

Os dados armazenados no LocalStack local são removidos ao encerrar os containers.

## Uso de IA

Usei Claude na elaboração inicial do projeto e Copilot no VS Code para investigar e corrigir problemas de Docker, Go, integração com DynamoDB e consultas. Também usei IA para revisar os requisitos e atualizar a documentação. A modelagem, as decisões finais e a validação do resultado são minhas.
