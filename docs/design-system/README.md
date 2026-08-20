# Design System Korp

## Direção

A interface combina linguagem corporativa, industrial e operacional. O objetivo é apresentar dados densos com clareza, sem parecer um template genérico ou uma landing page.

## Tokens principais

| Token | Valor | Uso |
|---|---|---|
| Korp Navy 900 | `#203B49` | navegação e superfícies estruturais |
| Korp Navy 800 | `#2B4859` | títulos, ícones e controles secundários |
| Korp Pink 500 | `#FC064B` | marca, foco e acento decorativo |
| Korp Pink 600 | `#D00442` | CTA e texto pequeno sobre fundo claro |
| Korp Blue 400 | `#8CB2CA` | apoio visual e estados neutros |
| Success 600 | `#197A5B` | conclusão confirmada |
| Danger 600 | `#C92A45` | falhas e validação |

## Proporção visual

```text
70% superfícies neutras
20% azul estrutural
 8% azul secundário
 2% magenta de destaque
```

## Regras

- magenta é acento, não fundo dominante;
- cantos usam raios moderados;
- status nunca depende somente de cor;
- tabelas preservam alinhamento numérico e legibilidade;
- motion comunica transição ou processamento;
- telas funcionam sem animação;
- componentes mantêm foco visível e navegação por teclado;
- mobile reorganiza conteúdo em vez de comprimir o desktop.

## Korp Cut

```css
clip-path: polygon(0 0, calc(100% - 14px) 0, 100% 14px, 100% 100%, 0 100%);
```

O recorte é reservado para marca, cards especiais e estados de processo. Inputs e tabelas permanecem retangulares para preservar usabilidade.

## Componentes do MVP

- shell e navegação;
- botão primário e secundário;
- inputs e selects;
- feedback de validação;
- cards;
- tabelas;
- status badges;
- empty, loading e error states;
- timeline de fechamento;
- documento imprimível.

Novos componentes só entram no design system quando possuem uso concreto.
