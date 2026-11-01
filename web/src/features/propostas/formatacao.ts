import type { Proposta } from "./api/propostas";

const dataHora = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
  timeZone: "America/Sao_Paulo",
});

// o aviso não traz o id separado: o servidor põe em destino.rota (`/caixa?proposta=<id>`)
export function idDaProposta(rota: string | undefined): string | undefined {
  if (rota === undefined) return undefined;
  try {
    const id = new URL(rota, "http://local").searchParams.get("proposta");
    return id === null || id === "" ? undefined : id;
  } catch {
    return undefined;
  }
}

export function textoDoResultado(proposta: Proposta): string | undefined {
  if (proposta.status === "aprovada" && proposta.ferramenta === "responder_cliente") {
    return "Aprovada — pergunta enviada ao cliente";
  }
  if (proposta.status === "aprovada") return "Aprovada — aviso de prazo aberto para a equipe";
  if (proposta.status === "recusada") return "Recusada";
  if (proposta.status !== "nao_se_aplica") return undefined;
  const motivo = proposta.motivoRecusa ?? "";
  return motivo === "" ? "Não se aplica" : `Não se aplica — ${motivo}`;
}

export function textoDaDecisao(proposta: Proposta): string | undefined {
  if (proposta.decididaPor === undefined || proposta.decididaEm === undefined) return undefined;
  const quando = dataHora.format(new Date(proposta.decididaEm)).replace(",", "");
  return `${proposta.decididaPor.nome}, ${quando}`;
}
