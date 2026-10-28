import type { components } from "@/api/esquema";

// atalhos para os esquemas do contrato; nenhum campo é redeclarado à mão
export type Processo = components["schemas"]["Processo"];
export type FichaProcesso = components["schemas"]["FichaProcesso"];
export type Movimentacao = components["schemas"]["Movimentacao"];
export type Leitura = components["schemas"]["LeituraMovimentacao"];
export type Prazo = components["schemas"]["Prazo"];
export type Situacao = Processo["situacao"];
export type TipoDeMovimentacao = NonNullable<Leitura["tipo"]>;
