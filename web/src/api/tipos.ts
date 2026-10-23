import type { components } from "./esquema";

// atalhos para os esquemas do contrato; nenhum campo é redeclarado à mão
export type Eu = components["schemas"]["Eu"];
export type ConversaResumo = components["schemas"]["ConversaResumo"];
export type Mensagem = components["schemas"]["Mensagem"];
export type Canal = ConversaResumo["canal"];
