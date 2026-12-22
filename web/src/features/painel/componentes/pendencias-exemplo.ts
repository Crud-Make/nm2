import type { ItemPendente, PessoaComPendencias } from "../api/pendencias-equipe";

// spec 096: prévia com nomes fictícios enquanto o escritório não tem pendência; some com o primeiro dado real
const ID = (n: number) => `00000000-0000-4000-8000-0000000009${String(n).padStart(2, "0")}`;

function amanha(hoje: string): string {
  return new Date(Date.parse(`${hoje}T12:00:00Z`) + 86_400_000).toISOString().slice(0, 10);
}

const item = (n: number, extra: Omit<ItemPendente, "id" | "destino">): ItemPendente => ({
  id: ID(n),
  destino: "/controladoria",
  ...extra,
});

export interface PessoaDoExemplo extends PessoaComPendencias {
  funcao: string;
}

// São Paulo não tem horário de verão desde 2019: -03:00 fixo
function daAna(hoje: string): ItemPendente[] {
  return [
    item(1, {
      tipo: "tarefa",
      titulo: "Protocolar contestação",
      clienteNome: "João Pereira",
      prazo: `${hoje}T18:00:00-03:00`,
      fatal: true,
      papel: "responsavel",
    }),
    item(2, {
      tipo: "documento",
      titulo: "Faltam RG, Comprovante de residência",
      clienteNome: "Maria Oliveira",
      fatal: false,
      papel: "advogado",
    }),
    item(3, {
      tipo: "pendencia",
      titulo: "Divergência no número do processo",
      clienteNome: "João Pereira",
      fatal: false,
      papel: "advogado",
    }),
  ];
}

function doBruno(hoje: string): ItemPendente[] {
  return [
    item(4, {
      tipo: "tarefa",
      titulo: "Juntar procuração",
      clienteNome: "Carlos Santos",
      prazo: `${amanha(hoje)}T17:00:00-03:00`,
      fatal: false,
      papel: "responsavel",
    }),
    item(5, {
      tipo: "documento",
      titulo: "Faltam CTPS, Extrato do FGTS",
      clienteNome: "Carlos Santos",
      fatal: false,
      papel: "estagiario",
    }),
  ];
}

export function pessoasDoExemplo(hoje: string): PessoaDoExemplo[] {
  return [
    {
      usuarioId: ID(10),
      nome: "Ana Souza",
      funcao: "advogada",
      total: 3,
      fatais: 1,
      itens: daAna(hoje),
    },
    {
      usuarioId: ID(11),
      nome: "Bruno Lima",
      funcao: "estagiário",
      total: 2,
      fatais: 0,
      itens: doBruno(hoje),
    },
  ];
}
