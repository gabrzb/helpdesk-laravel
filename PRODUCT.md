# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users
- **Funcionários (clientes do helpdesk):** pessoas de uma empresa que travaram em algo de TI (impressora, acesso, rede, equipamento). Abrem um chamado, anexam um print, e voltam quando recebem e-mail de resposta. Uso esporádico, muitas vezes com pressa ou irritação.
- **Atendentes de TI:** equipe interna pequena. Deixam o painel aberto o dia todo, pegam chamados, respondem, fecham. Precisam ver de relance o que chegou e o que está há mais tempo esperando.

## Product Purpose
Helpdesk interno de TI em tempo real. Sucesso: nenhum chamado fica esquecido (escala sozinho após 24h sem resposta do atendente) e o funcionário sabe sempre em que pé está o pedido.

## Operating Context
- Atendente: painel aberto numa aba fixa, atualizado ao vivo via WebSocket; alterna entre fila e conversa do chamado.
- Funcionário: chega pela lista dos próprios chamados ou pelo link do e-mail "Nova resposta".
- Também existe uma API JSON com token para integrações.

## Capabilities and Constraints
- Papéis: `customer` (funcionário) e `agent` (atendente). Registro aberto só cria funcionários.
- Status: `open` (Aberto), `waiting_customer` (Aguardando você / Aguardando funcionário), `escalated` (Escalado), `closed` (Fechado).
- Anexos: PDF, PNG, JPG, GIF, WebP, TXT; até 5 arquivos de 5 MB por mensagem.
- Atendente assume, responde e fecha; funcionário abre e responde. Chamado fechado não recebe mensagens.
- Stack: Laravel for Go + Inertia v3 + React + TypeScript + Tailwind v4.
- Idioma da interface: português do Brasil.

## Brand Commitments
Sem marca própria. Nome de trabalho: "Helpdesk". Identidade visual delegada.

## Evidence on Hand
Nenhum dado real, depoimento ou métrica. Não inventar números de SLA, clientes ou estatísticas.

## Product Principles
1. Estado do chamado sempre explícito: quem está esperando quem.
2. O mais antigo esperando aparece primeiro para o atendente.
3. Abrir um chamado deve levar segundos: assunto, descrição, anexo opcional.
4. Tempo real sem susto: atualizações chegam sem perder o que o usuário está digitando.

## Accessibility & Inclusion
WCAG 2.2 AA: label em todo campo, foco visível, contraste AA, status nunca comunicado só por cor.
