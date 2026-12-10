import { janelaAberta } from "./limites";

const MINUTO = 60_000;
const DIA = 24 * 60;
const DUAS_HORAS = 120 * MINUTO;

// "2h10", "2h", "35 min", "menos de 1 min"; uma conta só para o relógio e para o aviso de bloqueio
export function duracaoCurta(ms: number): string {
  const minutos = Math.floor(ms / MINUTO);
  if (minutos < 1) return "menos de 1 min";
  if (minutos < 60) return `${minutos} min`;
  if (minutos >= DIA) {
    const dias = Math.floor(minutos / DIA);
    return dias === 1 ? "1 dia" : `${dias} dias`;
  }
  const resto = minutos % 60;
  const horas = Math.floor(minutos / 60);
  return resto === 0
    ? `${horas}h`
    : `${horas}h${String(resto).padStart(2, "0")}`;
}

export interface RelogioDaJanela {
  texto: string;
  // 2 h ou menos para fechar
  emDestaque: boolean;
}

// undefined = janela fechada (nada de relógio)
export function relogioDaJanela(
  janelaAbertaAte: string | undefined,
  agora = Date.now(),
): RelogioDaJanela | undefined {
  if (!janelaAberta(janelaAbertaAte, agora) || janelaAbertaAte === undefined)
    return undefined;
  const falta = Date.parse(janelaAbertaAte) - agora;
  const duracao = duracaoCurta(falta);
  return {
    texto: `Janela fecha em ${duracao}`,
    emDestaque: falta <= DUAS_HORAS,
  };
}

// o único lugar que decide o texto do envio bloqueado (spec 010, comportamento 5)
export function motivoDoEnvioBloqueado(
  janelaAbertaAte: string | undefined,
  agora = Date.now(),
): string {
  if (janelaAbertaAte === undefined) {
    return "O cliente ainda não escreveu: só dá para começar a conversa com um template.";
  }
  const fechadaHa = duracaoCurta(agora - Date.parse(janelaAbertaAte));
  return `Janela de 24 h fechada há ${fechadaHa}; o cliente precisa escrever ou use um template.`;
}
