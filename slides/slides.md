---
theme: default
background: '#ffffff'
title: Criando seu primeiro agente IA com Go
info: |
  Workshop sobre construção de agentes de IA usando Go no Cloud Shell da GCP.
class: text-center
drawings:
  persist: false
transition: slide-left
mdc: true
colorSchema: light
fonts:
  sans: 'Helvetica Neue, Helvetica, Arial'
  provider: none
---

# Criando seu primeiro agente IA com Go

<div class="abs-br m-6 text-sm" style="color:#94a3b8">
  Alexandre Cabral Bedeschi · 2026
</div>

<!--
Boas-vindas. Apresente-se rapidamente — nome, de onde vem, por que Go e IA.

Contexto do workshop: vamos construir um agente de IA do zero, rodando no Cloud Shell, sem precisar instalar nada localmente. Ao final teremos um chat com personalidade, busca no Google em tempo real, geração de imagens via MCP e tracing no GCP Cloud Trace.

Pergunte rapidamente quem já usou Go em produção e quem já experimentou alguma API de LLM — ajuda a calibrar o ritmo.

────────────────────────────────────────────────────────
Os slides estão divididos por seção em ./pages/ (importados via `src:` abaixo).
Os estilos globais ficam em ./style.css.
────────────────────────────────────────────────────────
-->

---
src: ./pages/01-intro.md
---

---
src: ./pages/02-projeto.md
---

---
src: ./pages/03-ferramentas.md
---

---
src: ./pages/04-agente.md
---

---
src: ./pages/05-prompt-engineering.md
---

---
src: ./pages/06-mcp.md
---

---
src: ./pages/07-adk.md
---

---
src: ./pages/08-antigravity-cli.md
---

---
src: ./pages/09-go-ia.md
---

---
src: ./pages/10-encerramento.md
---
