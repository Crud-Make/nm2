import type { Mensagem } from "@/api/tipos";

export type Midia = NonNullable<Mensagem["midia"]>;

const DIA = 24 * 60 * 60_000;
// o job tenta baixar enquanto o media id da Meta vale (7 dias); depois, indisponível (spec 005, cenários de falha)
const VALIDADE_DO_MEDIA_ID = 7 * DIA;

export type SituacaoDaMidia =
  "pronta" | "enviando" | "nao_enviada" | "baixando" | "indisponivel";

export const avisoDaSituacao: Record<
  Exclude<SituacaoDaMidia, "pronta">,
  string
> = {
  enviando: "Enviando…",
  nao_enviada: "Arquivo não enviado",
  baixando: "Baixando…",
  indisponivel: "Mídia indisponível",
};

// a mensagem otimista do envio ainda não tem arquivo no servidor: nunca pedir a rota da mídia para ela
export function situacaoDaMidia(
  { status, enviadaEm }: Pick<Mensagem, "status" | "enviadaEm">,
  midia: Midia,
  agora = Date.now(),
): SituacaoDaMidia {
  if (status === "enviando") return "enviando";
  if (midia.disponivel) return "pronta";
  if (status === "falhou") return "nao_enviada";
  return agora - new Date(enviadaEm).getTime() < VALIDADE_DO_MEDIA_ID
    ? "baixando"
    : "indisponivel";
}

const unidades = ["B", "KB", "MB", "GB"];

export function tamanhoLegivel(bytes: number): string {
  let valor = bytes;
  let unidade = 0;
  while (valor >= 1024 && unidade < unidades.length - 1) {
    valor /= 1024;
    unidade += 1;
  }
  const casas = unidade === 0 || valor >= 10 ? 0 : 1;
  return `${valor.toLocaleString("pt-BR", { maximumFractionDigits: casas })} ${unidades[unidade]}`;
}

// gravação do navegador (webm) pode não dizer a duração: mostra 0:00 em vez de NaN
export function duracaoLegivel(segundos: number): string {
  const total =
    Number.isFinite(segundos) && segundos > 0 ? Math.floor(segundos) : 0;
  const minutos = Math.floor(total / 60);
  return `${minutos}:${String(total % 60).padStart(2, "0")}`;
}

const extensaoPorMime: Record<string, string> = {
  "application/pdf": "PDF",
  "application/msword": "DOC",
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
    "DOCX",
  "application/vnd.ms-excel": "XLS",
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": "XLSX",
  "application/vnd.ms-powerpoint": "PPT",
  "application/vnd.openxmlformats-officedocument.presentationml.presentation":
    "PPTX",
  "text/plain": "TXT",
};

export function extensaoDoDocumento({ nomeArquivo, mime }: Midia): string {
  const doNome = nomeArquivo?.match(/\.([a-z0-9]{1,5})$/i)?.[1];
  if (doNome !== undefined) return doNome.toUpperCase();
  return (
    (Object.hasOwn(extensaoPorMime, mime)
      ? extensaoPorMime[mime]
      : undefined) ?? "ARQ"
  );
}
