import type { ComponentType, ReactNode } from "react";

import type { Pasta } from "../api/pasta";

// o que é de outra feature vem de quem monta a tela (decisão 005): ligações (spec 050), minutas
// (spec 019), a conversa da equipe (spec 041) e o scanner (features/documentos)
export type DoContato = ComponentType<{ contatoId: string }>;
export type Escaneador = ComponentType<{ pasta: Pasta; aoFechar: () => void }>;

export interface Navegacao {
  aoAbrirProcesso: (id: string) => void;
  aoAbrirAudiencia: (id: string) => void;
  aoAbrirConversa: (conversaId: string) => void;
}

export interface DaRota extends Navegacao {
  ligacoes: DoContato;
  minutas: DoContato;
  escanear: Escaneador;
  conversa: ReactNode;
  admin: boolean;
  // gestor ou admin: trava e autoriza o processamento do cliente
  gestor: boolean;
  // o chat do Caco (features/chat) com a pasta aberta como contexto (spec 077, 4b)
  caco: (clienteId?: string) => ReactNode;
}
