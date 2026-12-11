import type { ComponentType } from "react";

// quem monta o painel passa o escolhedor de template da caixa (spec 036, item 27)
export type Template = ComponentType<{ conversaId: string; aoFechar: () => void }>;

// e o histórico de ligações do contato (spec 050)
export type Ligacoes = ComponentType<{ contatoId: string }>;

// e as reuniões de venda do contato, com análise e transcrição ao vivo (spec 037, ficha do lead)
export type Reunioes = ComponentType<{ contatoId: string }>;
