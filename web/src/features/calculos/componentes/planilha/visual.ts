// classes comuns ao formulário e ao resultado dos cálculos (tokens em ../calculos.css)

// título de seção: Royal Deep Blue no claro, Ice Blue no escuro; hierarquia por peso, sem cartão
export const TITULO_DE_SECAO = "text-[15px] font-semibold text-(--calc-titulo)";

// marca âmbar com texto (ex.: "em conferência")
export const CHIP_ATENCAO =
  "inline-flex items-center rounded-sm bg-atencao-fundo px-1.5 py-0.5 text-[11px] font-medium whitespace-nowrap text-atencao";

// marca de erro com texto (ex.: "falta corrigir")
export const CHIP_ERRO =
  "inline-flex items-center rounded-sm bg-destructive/10 px-1.5 py-0.5 text-[11px] font-medium whitespace-nowrap text-destructive";

// botão primário dos cálculos: Royal Deep Blue no claro, Skyline no escuro (texto Midnight Navy)
export const BOTAO_PRIMARIO =
  "bg-(--calc-botao) text-(--calc-botao-texto) hover:bg-(--calc-botao-pairar)";

// as três colunas (design.md §6): o cartão é da casca; cada coluna traz cabeçalho e miolo
export const CARTAO_DA_COLUNA =
  "flex h-full min-h-0 flex-col overflow-hidden rounded-lg border bg-card text-card-foreground";
export const CABECALHO_DA_COLUNA =
  "flex shrink-0 items-center justify-between gap-2 px-5 pt-4 pb-3";
export const TITULO_DA_COLUNA = "text-base font-semibold text-foreground";
// bloco dentro da coluna: borda fina, sem sombra
export const BLOCO_DA_COLUNA = "rounded-md border bg-background/40";
