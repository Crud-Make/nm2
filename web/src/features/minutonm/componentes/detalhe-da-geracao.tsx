import type { Minuta } from "../api/minutas";
import { textoDaAderencia, textoDaEtapa, textoDoEstilo } from "../formatacao";

// gerando: a etapa atual; pronta: o estilo, a aderência e as orientações que entraram (spec 019 e 056)
export function DetalheDaGeracao({ minuta }: { minuta: Minuta }) {
  if (minuta.estado === "gerando") {
    const etapa = textoDaEtapa(minuta);
    return etapa === undefined ? null : (
      <p className="mt-1 text-sm text-muted-foreground">{etapa}…</p>
    );
  }
  if (minuta.estado !== "pronta") return null;
  const habilidades = minuta.habilidades ?? [];
  const partes = [
    textoDoEstilo(minuta),
    textoDaAderencia(minuta),
    habilidades.length > 0
      ? `Orientações: ${habilidades.map((h) => h.nome).join(", ")}`
      : undefined,
  ].filter((parte) => parte !== undefined);
  if (partes.length === 0) return null;
  return <p className="mt-1 text-sm text-muted-foreground">{partes.join(" · ")}</p>;
}
