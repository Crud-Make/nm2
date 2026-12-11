import type { DocumentoDoProcesso } from "../api/arquivos";

// spec 056, item 24: o texto invisível ou dirigido à IA não foi para a geração; o advogado vê o começo dele
export function TextoEscondido({
  documento,
}: {
  documento: DocumentoDoProcesso;
}) {
  if (documento.textoEscondido !== true) return null;
  return (
    <div className="w-full space-y-1">
      <p className="text-sm font-medium text-destructive">
        Texto escondido encontrado: ficou fora da geração.
      </p>
      {documento.trechoEscondido !== undefined &&
        documento.trechoEscondido !== "" && (
          <blockquote className="border-l-2 border-border pl-3 text-sm break-words whitespace-pre-wrap text-texto-2">
            {documento.trechoEscondido}
          </blockquote>
        )}
    </div>
  );
}
