---
version: 1
slug: "resources-js-pages"
primary_target: "resources/js/pages"
related_targets: []
---

Scope: app inteiro (login, registro, meus chamados, novo chamado, conversa do chamado, fila do atendente). Mode: Operate.
Audience/job: atendente de TI com a fila aberta o dia todo; funcionário que abre e acompanha um chamado.

## Direction contract
THESIS: a fila é uma triagem. Cada chamado usa uma pulseira cuja cor diz há quanto tempo alguém espera e quem precisa agir. Recusa o helpdesk padrão (sidebar cinza com badges de status iguais).
OWN-WORLD: chão verde-acinzentado claro, de papel hospitalar (#F2F6F4), e barra superior verde-escura cor de jaleco cirúrgico (#0E4D47). Tinta #13201E. Pulseiras na escala de Manchester: azul (aguardando funcionário), amarelo → laranja (aberto, conforme o relógio de 24h corre), vermelho (escalado) e cinza (fechado). Atkinson Hyperlegible Next na interface e Atkinson Mono para números de protocolo e tempos. Tabelas com filetes de 1px e raio de 6px nos controles.
STORY: o atendente bate o olho na fila, vê o vermelho e o laranja no topo, abre o chamado, responde ou assume e fecha. O funcionário abre um chamado em segundos e sempre sabe de quem é a vez.
FIRST VIEWPORT: barra verde com a marca, a navegação e o status da conexão. Abaixo dela, o título "Fila" com filtros segmentados que mostram a contagem de cada cor, e a tabela da fila com o mais antigo primeiro. A primeira coluna é a pulseira, com um preenchimento que mostra quanto das 24h já passou. A ação principal é a própria linha, que abre o chamado.
FORM: triagem/pulseiras de pronto-socorro (escolha IMPECCABLE'S PICK, rank 1 da minha lista); seed:b3b98e160b98b1a7. Raises: Cassette J-card → o relógio de 24h aparece como orçamento que enche dentro da pulseira; Timetable rack → a hierarquia da tabela vem de peso e caixa, não de tamanho.
FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
