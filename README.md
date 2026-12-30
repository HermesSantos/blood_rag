# RAG Blood

Perguntas sobre a documentação da linguagem Blood.

O backend busca a documentação no GitHub, gera embeddings e grava os trechos no Postgres/pgvector. Na pergunta, a busca vetorial traz candidatos e um rerank reordena os trechos antes da resposta. Dá para usar Gemini ou Cohere.

## Subir

1. Copie `.env.example` para `.env` e preencha a chave do provedor.
2. Escolha o provedor com `LLM_PROVIDER=gemini` ou `LLM_PROVIDER=cohere`.
3. `docker compose up --build`
4. Front: `cd app-front && bun dev`

Para Gemini, defina `GEMINI_API_KEY`. Para Cohere, defina `COHERE_API_KEY`. Se `LLM_PROVIDER` estiver vazio, o backend usa Gemini quando essa chave existir; senão, Cohere.

`GITHUB_TOKEN` é opcional. Sem ele, o GitHub limita as consultas anônimas por IP. Com um personal access token, o ingest autentica as chamadas e usa a cota da conta.

A API fica em `http://localhost:8080`. Se o banco estiver vazio, ou se o provedor/modelo de embedding mudou, a indexação começa no start. Para reindexar: `POST /api/ingest`.

Os embeddings de Gemini e Cohere não são intercambiáveis. Depois de trocar o provedor, espere o ingest terminar antes de usar o chat.

O chat do Vue usa `POST /api/chat`. A API busca 24 trechos no pgvector, reordena com o reranker do provedor e envia os 8 melhores ao modelo. Na Cohere isso usa `rerank-v5.0-fast`. No Gemini, o próprio modelo de chat pontua os candidatos. Se o rerank falhar, vale a ordem vetorial.

## Banco

Depois da indexação, cada trecho da documentação fica na tabela `chunks`, com o texto, o arquivo de origem, a URL no GitHub e o embedding.

![Chunks da documentação Blood no Postgres](docs/chunks-exemplo.png)

## Exemplo

Pergunta: `Como lidar com condicionais?`

![Chat respondendo sobre condicionais em Blood](docs/chat-exemplo.png)

