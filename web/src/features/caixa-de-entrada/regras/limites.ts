import type { Canal } from "@/api/tipos";

// limites da Meta por canal (spec 005, cenários 3 e 5; instagram/messaging-api-enviar.md:152 e :165)
const MB = 1024 * 1024;

export type Escolha = "documento" | "fotos-e-videos";

interface Regra {
  mimes: readonly string[];
  maximo: number;
  rotulo: string;
}

const documentosWhatsapp = [
  "application/pdf",
  "application/msword",
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
  "application/vnd.ms-excel",
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  "application/vnd.ms-powerpoint",
  "application/vnd.openxmlformats-officedocument.presentationml.presentation",
  "text/plain",
];

const whatsapp: Regra[] = [
  { mimes: documentosWhatsapp, maximo: 100 * MB, rotulo: "Documento" },
  { mimes: ["image/jpeg", "image/png"], maximo: 5 * MB, rotulo: "Foto" },
  { mimes: ["video/mp4"], maximo: 16 * MB, rotulo: "Vídeo" },
];

const regras: Record<Canal, Regra[]> = {
  whatsapp,
  // a Evolution manda pelo WhatsApp: mesmos limites (spec 068)
  evolution: whatsapp,
  instagram: [
    { mimes: ["application/pdf"], maximo: 25 * MB, rotulo: "PDF" },
    { mimes: ["image/jpeg", "image/png"], maximo: 8 * MB, rotulo: "Foto" },
    {
      mimes: [
        "video/mp4",
        "video/ogg",
        "video/x-msvideo",
        "video/quicktime",
        "video/webm",
      ],
      maximo: 25 * MB,
      rotulo: "Vídeo",
    },
  ],
};

export function ehFotoOuVideo(mime: string): boolean {
  return mime.startsWith("image/") || mime.startsWith("video/");
}

// o `accept` do seletor de arquivo de cada opção do clipe
export function tiposAceitos(canal: Canal, escolha: Escolha): string {
  const todas = regras[canal].flatMap((regra) => regra.mimes);
  return todas
    .filter((mime) => ehFotoOuVideo(mime) === (escolha === "fotos-e-videos"))
    .join(",");
}

function emMb(bytes: number): string {
  return `${Math.round(bytes / MB)} MB`;
}

// undefined = pode enviar; texto = o motivo, mostrado antes de subir
export function motivoDeRecusa(
  canal: Canal,
  arquivo: { type: string; size: number },
) {
  const regra = regras[canal].find((r) => r.mimes.includes(arquivo.type));
  if (regra === undefined) {
    return canal === "instagram"
      ? "No Instagram só dá para enviar PDF, foto (JPG ou PNG) ou vídeo."
      : "Tipo de arquivo não aceito pelo WhatsApp.";
  }
  if (arquivo.size > regra.maximo)
    return `${regra.rotulo} acima de ${emMb(regra.maximo)}.`;
  return undefined;
}

// WhatsApp conta caracteres; Instagram conta bytes em UTF-8
export function sobraDoTexto(canal: Canal, texto: string): number {
  if (canal === "instagram")
    return 1000 - new TextEncoder().encode(texto).length;
  return 4096 - [...texto].length;
}

// sem data ou no passado: janela de 24 h fechada (contrato, ConversaResumo.janelaAbertaAte)
export function janelaAberta(
  janelaAbertaAte: string | undefined,
  agora = Date.now(),
): boolean {
  return janelaAbertaAte !== undefined && Date.parse(janelaAbertaAte) > agora;
}
