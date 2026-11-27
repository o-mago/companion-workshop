---
layout: section
---

# Go no Ecossistema de IA

<!--
Uma dúvida comum: "por que Go para IA se todo mundo usa Python?" Vamos endereçar isso diretamente.
-->

---

# O que Go Suporta Hoje

<div class="grid grid-cols-2 gap-8 mt-1">
<div>

**SDKs Oficiais**

<div class="text-sm">

| Pacote | Descrição |
|--------|-----------|
| `google.golang.org/adk` | Agent Development Kit (`v1` / `v2`) |
| `google.golang.org/genai` | Gemini / Gemini Enterprise |
| `github.com/modelcontextprotocol/go-sdk` | MCP server/client |

</div>

</div>
<div>

<div class="card card-green text-sm">

**ADK em Go (GA — v1 e v2)**

A versão Python ainda tem mais exemplos, mas o Go já entrega em produção:

- `LLMAgent`, `Runner`, `Session` e Workflow Runtime (`v2`)
- Built-in tools (GoogleSearch) e custom function tools
- Streaming de eventos via `range`
- Multi-agent, protocolo A2A e MCP
- Telemetria nativa com OpenTelemetry

</div>

</div>
</div>

<div class="hl hl-blue mt-2 text-sm">

**Por que Go?** Performance, binários pequenos, tipagem forte, excelente para servidores HTTP — ideal para agentes em produção na nuvem.

</div>

<!--
Seja honesto sobre o estado do ADK em Go: já está estável (GA), inclusive com o ADK Go 2.0 (`google.golang.org/adk/v2`, lançado em jun/2026) trazendo workflows em grafo e HITL. A API é confiável, a documentação está em adk.dev e os recursos essenciais para produção já estão lá.

A escolha de Go faz sentido quando o agente precisa ser um serviço de produção: startup rápido, memória baixa, binário único sem dependências, tipagem forte que pega bugs em compile time.

Python domina no mundo de ML/treino de modelos, mas para servir um agente como API HTTP, Go tem vantagens reais. O ecossistema está crescendo rápido — SDKs oficiais do Google já existem.
-->
