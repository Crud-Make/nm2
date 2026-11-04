// tipos aceitos e limite do envio (spec 050, itens 1 e 2)
const EXTENSOES = ["mp3", "m4a", "ogg", "opus", "wav", "webm"] as const;
export const LIMITE_EM_BYTES = 25 * 1024 * 1024;
export const ACEITA = EXTENSOES.map((e) => `.${e}`).join(",");
export const MENSAGEM_GRANDE = "O áudio é grande demais (limite de 25 MB).";

export function problemaDoAudio(arquivo: File): string | undefined {
  const extensao = arquivo.name.split(".").pop()?.toLowerCase() ?? "";
  if (!EXTENSOES.some((e) => e === extensao)) {
    return "Formato não aceito. Envie mp3, m4a, ogg, opus, wav ou webm.";
  }
  if (arquivo.size > LIMITE_EM_BYTES) return MENSAGEM_GRANDE;
  return undefined;
}

export function duracao(segundos: number): string {
  const m = Math.floor(segundos / 60);
  return `${m}:${String(segundos % 60).padStart(2, "0")}`;
}

export function quando(iso: string, agora = new Date()): string {
  const d = new Date(iso);
  const hora = d.toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
  if (d.toDateString() === agora.toDateString()) return `Hoje, ${hora}`;
  return `${d.toLocaleDateString("pt-BR")}, ${hora}`;
}
