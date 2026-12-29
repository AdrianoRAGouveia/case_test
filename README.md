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

O seed cria 15 eventos válidos para os três desenvolvedores, cobrindo as três ferramentas e mais de um mês, além de três eventos inválidos para demonstrar as respostas de validação da API.

## 3. Consultar na aplicação

1. Abra http://localhost:4200.
2. Informe um dos IDs de demonstração, por exemplo `dev-ADRIANO` (os IDs diferenciam maiúsculas de minúsculas).
3. Selecione o mês UTC atual.
4. Clique em **Consultar**.

## 4. Consultar pela API

Para registrar um evento, consultar os eventos e obter o resumo:

```bash
curl -i http://localhost:8080/health
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-ADRIANO","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'
curl -i "http://localhost:8080/developers/dev-ADRIANO/events?limit=10"
curl -i "http://localhost:8080/developers/dev-ADRIANO/summary?month=$(date -u +%Y-%m)"
curl -i http://localhost:8080/developers/dev-ADRIANO/summary
```

Se repetir o `POST` de exemplo, a API responderá `409 Conflict`, pois o `event_id` já foi usado. Para registrar outro evento, envie um UUID novo.

Também é possível executar essas consultas e alguns exemplos inválidos pelo script:

```bash
./scripts/consultas.sh dev-ADRIANO
```

Rotas disponíveis:

- `POST /events`: registra um evento.
- `GET /developers/{id}/events`: lista eventos. Aceita `limit` de 1 a 100 e `next_token` para continuar a paginação.
- `GET /developers/{id}/summary?month=YYYY-MM`: consulta o resumo mensal. O parâmetro `month` é opcional; quando omitido, a API usa o mês atual em UTC.
- `GET /health`: verifica se a API consegue acessar o banco.

## 5. Decisões da implementação

### Modelagem do DynamoDB

A tabela usa uma chave primária composta por `pk` (partition key) e `sk` (sort key):

- Cada evento é gravado com `pk=DEV#<developer_id>` e `sk=EVT#<timestamp>#<event_id>`. Assim, a API consulta os eventos de uma pessoa desenvolvedora pela partition key e os obtém em ordem cronológica pela sort key. O prefixo `EVT#YYYY-MM` também permite buscar os eventos de um mês sem varrer a tabela.
- Para garantir que um `event_id` não seja gravado duas vezes, a escrita é transacional: além do evento, grava um registro de controle com `pk=EVENT#<event_id>` e `sk=LOCK`. Se esse identificador já existir, a API responde `409 Conflict`.

### Comunicação entre frontend e API

O frontend chama a API por caminhos relativos iniciados por `/api`. No ambiente Docker, o servidor Angular encaminha essas chamadas para `http://api:8080` e remove o prefixo `/api`, conforme `frontend/proxy.docker.conf.json`. O navegador acessa a aplicação e a API pelo mesmo host, evitando a necessidade de configurar CORS para esse fluxo local.

## 6. Executar testes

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

## Limitações e próximos passos

Esta entrega é voltada à execução local do case: usa LocalStack e não inclui deploy em AWS nem autenticação de usuários. Para uma implantação real, configuraria o acesso ao DynamoDB da AWS com permissões IAM apropriadas, adicionaria autenticação e definiria uma estratégia de retenção dos dados.

## Uso de IA

Utilizei o Claude na elaboração inicial do projeto e GitHub Copilot no VS Code para investigar e corrigir problemas relacionados ao Docker, Go, integração com DynamoDB e consultas. Também utilizei IA para revisar requisitos, atualizar a documentação e apoiar meu aprendizado em Go e no desenvolvimento frontend, especialmente com Angular a qual ainda tenho pouca experiência. A modelagem, as decisões finais e a validação dos resultados ficaram sob minha responsabilidade. 
