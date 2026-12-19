import type { MensagemChat } from "./api/mensagens";

// mudança da pasta intercalada na conversa (spec 074, item 8): "Você alterou o status..."
export interface EventoDaPasta {
  id: string;
  quando: string;
  texto: string;
}

export type ItemDaLinha =
  | { tipo: "dia"; chave: string; rotulo: string }
  | { tipo: "mensagem"; chave: string; m: MensagemChat }
  | { tipo: "evento"; chave: string; e: EventoDaPasta };

const DIA = new Intl.DateTimeFormat("pt-BR", {
  weekday: "long",
  day: "numeric",
  month: "long",
  timeZone: "America/Sao_Paulo",
});

// "sexta-feira, 15 de maio", no fuso de São Paulo
export function rotuloDoDia(iso: string): string {
  return DIA.format(new Date(iso));
}

// mensagens e eventos em ordem de data e hora, com o separador do dia antes do primeiro item de cada dia
export function intercalar(
  mensagens: MensagemChat[],
  eventos: EventoDaPasta[],
  rotulo: (iso: string) => string = rotuloDoDia,
): ItemDaLinha[] {
  const juntos = [
    ...mensagens.map((m) => ({
      quando: m.criadaEm,
      item: { tipo: "mensagem", chave: m.id, m } as const,
    })),
    ...eventos.map((e) => ({
      quando: e.quando,
      item: { tipo: "evento", chave: `ev-${e.id}`, e } as const,
    })),
  ].sort((a, b) => Date.parse(a.quando) - Date.parse(b.quando));
  const out: ItemDaLinha[] = [];
  let anterior = "";
  for (const { quando, item } of juntos) {
    const dia = rotulo(quando);
    if (dia !== anterior) out.push({ tipo: "dia", chave: `dia-${item.chave}`, rotulo: dia });
    anterior = dia;
    out.push(item);
  }
  return out;
}

// busca do cabeçalho: só as mensagens cujo texto tem o termo (sem diferenciar acento e maiúscula)
export function filtrarPorTexto(mensagens: MensagemChat[], termo: string): MensagemChat[] {
  const norma = (s: string) =>
    s
      .normalize("NFD")
      .replace(/\p{Diacritic}/gu, "")
      .toLowerCase();
  const t = norma(termo.trim());
  if (t === "") return mensagens;
  return mensagens.filter((m) => norma(m.texto).includes(t));
}
