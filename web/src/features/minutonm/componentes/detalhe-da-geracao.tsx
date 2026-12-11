import type { Minuta } from "../api/minutas";
import {
  PESQUISA_WEB_INDISPONIVEL,
  textoDaAderencia,
  textoDaEtapa,
  textoDoEstilo,
  textoDosArtigos,
} from "../formatacao";

// gerando: a etapa atual; pronta: estilo, aderência, orientações e legislação que entraram (spec 019 e 056)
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
    textoDosArtigos(minuta),
  ].filter((parte) => parte !== undefined);
  const semWeb = minuta.pesquisaWebIndisponivel === true;
  if (partes.length === 0 && !semWeb) return null;
  return (
    <p className="mt-1 text-sm text-muted-foreground">
      {partes.join(" · ")}
      {semWeb && (
        <span className="block text-atencao">{PESQUISA_WEB_INDISPONIVEL}</span>
      )}
    </p>
  );
}
