const LIMITE = 8 * 1024 * 1024;
const TIPOS = new Set(["image/jpeg", "image/png", "image/heic", "image/heif"]);

export function erroDaFoto(arquivo: File): string | undefined {
  const extensaoOk = /\.(jpe?g|png|heic|heif)$/i.test(arquivo.name);
  if (!TIPOS.has(arquivo.type) && !extensaoOk) return "Envie uma foto JPEG, PNG ou HEIC.";
  if (arquivo.size > LIMITE) return "A foto passa de 8 MB. Envie uma menor.";
  return undefined;
}
