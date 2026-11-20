import type { ContatoDaLista } from "./api/contatos";

const hora = new Intl.DateTimeFormat("pt-BR", {
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "America/Sao_Paulo",
});
const data = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  timeZone: "America/Sao_Paulo",
});

// 5532984793302 → +55 (32) 98479-3302; fora do padrão BR, só o + na frente
export function formatarTelefone(digitos: string): string {
  const br = /^55(\d{2})(\d{4,5})(\d{4})$/.exec(digitos);
  return br ? `+55 (${br[1]}) ${br[2]}-${br[3]}` : `+${digitos}`;
}

// nunca o id da Meta (spec 060, item 6)
export function rotuloDoContato(c: Pick<ContatoDaLista, "nome" | "telefone">): string {
  if (c.nome.trim() !== "") return c.nome;
  return c.telefone ? formatarTelefone(c.telefone) : "Sem nome";
}

export function ultimaAtividade(iso: string, agora = new Date()): string {
  const quando = new Date(iso);
  const dia = data.format(quando);
  if (dia === data.format(agora)) return `Hoje, ${hora.format(quando)}`;
  if (dia === data.format(new Date(agora.getTime() - 86_400_000))) {
    return `Ontem, ${hora.format(quando)}`;
  }
  return dia;
}
