import type { ItemPendente } from "../api/pendencias-equipe";

// spec 096/097: prévia com nomes fictícios enquanto a pessoa não tem pendência; some com o primeiro dado real
const ID = (n: number) => `00000000-0000-4000-8000-0000000009${String(n).padStart(2, "0")}`;

function amanha(hoje: string): string {
  return new Date(Date.parse(`${hoje}T12:00:00Z`) + 86_400_000).toISOString().slice(0, 10);
}

const item = (n: number, extra: Omit<ItemPendente, "id" | "destino" | "papel">): ItemPendente => ({
  id: ID(n),
  destino: "/controladoria",
  papel: "advogado",
  ...extra,
});

// São Paulo não tem horário de verão desde 2019: -03:00 fixo
export function itensDoExemplo(hoje: string): ItemPendente[] {
  return [
    item(1, {
      tipo: "tarefa",
      titulo: "Protocolar contestação",
      clienteNome: "João Pereira",
      prazo: `${hoje}T18:00:00-03:00`,
      fatal: true,
    }),
    item(2, {
      tipo: "documento",
      titulo: "Faltam RG, CPF, Comprovante de residência, Procuração, CTPS",
      faltando: ["RG", "CPF", "Comprovante de residência", "Procuração", "CTPS"],
      clienteNome: "Maria Oliveira",
      fatal: false,
    }),
    item(3, {
      tipo: "pendencia",
      titulo: "O número do processo na procuração não bate com o da petição",
      detalhe: "Divergência de dados",
      clienteNome: "João Pereira",
      fatal: false,
    }),
    item(4, {
      tipo: "tarefa",
      titulo: "Juntar procuração",
      clienteNome: "Carlos Santos",
      prazo: `${amanha(hoje)}T17:00:00-03:00`,
      fatal: false,
    }),
  ];
}
