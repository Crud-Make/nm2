import type { ComponentType } from "react";

// quem monta o painel passa o escolhedor de template da caixa (spec 036, item 27)
export type Template = ComponentType<{ conversaId: string; aoFechar: () => void }>;
