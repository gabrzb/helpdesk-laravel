---
name: Helpdesk
description: Fila de chamados de TI lida como pulseiras de triagem.
colors:
  ground: "#f2f6f4"
  panel: "#ffffff"
  rule: "#d5dfdb"
  rule-strong: "#b7c6c1"
  ink: "#13201e"
  ink-soft: "#46584f"
  scrub: "#0e4d47"
  scrub-deep: "#0a3934"
  scrub-tint: "#e3efec"
  scrub-ink: "#d8ece8"
  band-red: "#fbd7d1"
  band-red-fill: "#f4a597"
  band-red-ink: "#7a1a0e"
  band-orange: "#fde2c6"
  band-orange-fill: "#f7b77a"
  band-orange-ink: "#6e3504"
  band-yellow: "#fbf1b3"
  band-yellow-fill: "#efd762"
  band-yellow-ink: "#574400"
  band-blue: "#d6e7f9"
  band-blue-fill: "#a7cbef"
  band-blue-ink: "#133f6e"
  band-gray: "#e4e9e7"
  band-gray-ink: "#45514f"
  danger: "#b4261a"
typography:
  title:
    fontFamily: "Atkinson Hyperlegible Next, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 700
    lineHeight: 1.25
  body:
    fontFamily: "Atkinson Hyperlegible Next, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "Atkinson Hyperlegible Next, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 700
    letterSpacing: "0.04em"
  data:
    fontFamily: "Atkinson Hyperlegible Mono, ui-monospace, monospace"
    fontSize: "0.75rem"
    fontWeight: 400
rounded:
  md: "6px"
  lg: "8px"
  full: "9999px"
spacing:
  sm: "8px"
  md: "16px"
  lg: "24px"
components:
  button-primary:
    backgroundColor: "{colors.scrub}"
    textColor: "{colors.panel}"
    rounded: "{rounded.md}"
    padding: "10px 16px"
  button-primary-hover:
    backgroundColor: "{colors.scrub-deep}"
  button-secondary:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "10px 16px"
  wristband-escalated:
    backgroundColor: "{colors.band-red}"
    textColor: "{colors.band-red-ink}"
    rounded: "{rounded.full}"
    typography: "{typography.label}"
  card:
    backgroundColor: "{colors.panel}"
    rounded: "{rounded.lg}"
    padding: "16px"
---

# Design System: Helpdesk

## Overview

Um pronto-socorro de chamados. Cada chamado usa uma pulseira de triagem: a cor diz de quem é a vez e o preenchimento mostra quanto das 24 h de prazo já passou. A tela é de trabalho (modo Operate), usada o dia todo pela equipe de TI. A expressão fica na pulseira; o resto é papel claro, régua fina e tipografia legível.

## Colors

### Primary
**Scrub** (`#0e4d47`): o verde do jaleco. Aparece na barra superior, nos botões primários e no foco. Nunca é usado como cor de status.

### Neutral
O fundo é **ground** (`#f2f6f4`), um papel verde-acinzentado. Os cartões são **panel** (branco). As réguas são **rule** e **rule-strong**. A tinta é **ink**, e **ink-soft** marca o texto secundário.

### Named Rules
**A regra da pulseira.** As cores red, orange, yellow, blue e gray pertencem só ao status de triagem. Vermelho é escalado (24 h sem resposta). Amarelo vira laranja de forma contínua conforme o relógio corre. Azul significa que a TI respondeu e é a vez do funcionário. Cinza é fechado. Ações destrutivas não usam vermelho de pulseira: usam `danger` ou o estilo secundário.

## Typography

Atkinson Hyperlegible Next é a fonte do texto, e Atkinson Hyperlegible Mono a dos dados (protocolo `#00001`, horários e timers). Os números usam algarismos tabulares em toda a interface.

### Hierarchy
- **Título** (24px, 700): o nome da página e o assunto do chamado.
- **Corpo** (14px, 400): linhas da tabela e mensagens.
- **Rótulo** (12px, 700, caixa alta e espaçamento leve): cabeçalhos de coluna e metadados.
- **Dado** (mono, 12px): protocolo, carimbo de data e timer da pulseira.

## Layout

A largura máxima é 72rem (`max-w-6xl`) e não há barra lateral. No desktop a fila é uma tabela densa, com o assunto ocupando a coluna elástica. Abaixo de 640px, cada chamado vira um cartão com a pulseira e o protocolo no topo. A thread usa duas colunas no desktop (mensagens e ficha); no mobile a ficha vai para o fim.

## Elevation & Depth

A interface é plana, sem sombras. A separação vem da borda `rule` sobre o `panel` e do contraste com o `ground`.

## Shapes

Os cartões e a tabela têm raio de 8px, e os botões e campos, 6px. A pulseira é uma pílula e tem um furo de fecho (um ponto) à esquerda.

## Components

### Buttons
O botão primário é `scrub` sólido com texto branco. O secundário tem fundo branco, borda `rule-strong` e tinta `ink`. "Fechar chamado" é secundário, porque fechar não é emergência.

### Inputs / Fields
Os campos têm borda `rule-strong` e foco com contorno `scrub`. No erro, a borda fica `danger` e a mensagem aparece logo abaixo, ligada ao campo por `aria-describedby`.

### Navigation
A barra superior é `scrub`, com a marca, a navegação e o indicador "Ao vivo" (um ponto verde, que fica âmbar ao reconectar).

### Wristband (componente assinatura)
É uma pílula com o furo do fecho, o rótulo e um timer mono. O preenchimento (`--fill`) cresce de 0 a 100% ao longo das 24 h, e a cor do amarelo ao laranja é interpolada com `color-mix`.

## Do's and Don'ts

### Do:
- Ordene a fila por urgência: primeiro a cor, depois quem espera há mais tempo.
- Mostre ao funcionário uma legenda das cores na lista dele.
- Escreva rótulos de ação em pt-BR, no verbo: "Assumir chamado", "Enviar resposta".

### Don't:
- Não use cor de pulseira em nada que não seja status.
- Não acrescente sombras, gradientes ou ícones decorativos.
- Não mostre só a cor: a pulseira sempre carrega o rótulo em texto.
