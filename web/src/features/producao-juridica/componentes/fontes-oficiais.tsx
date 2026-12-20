import type { components } from "@/api/esquema";

type Fonte = components["schemas"]["FonteWeb"];

interface Props {
  fontes?: Fonte[];
  // a busca nos sites oficiais não rodou (spec 093, cenários de falha)
  indisponivel?: boolean;
}

// spec 093, item 11: os sites oficiais que a IA leu, cada um abrindo em aba nova
export function FontesOficiais({ fontes = [], indisponivel = false }: Props) {
  if (indisponivel) {
    return (
      <p className="text-xs text-muted-foreground">
        Não consegui consultar os sites oficiais agora; a resposta veio sem consulta.
      </p>
    );
  }
  if (fontes.length === 0) return null;
  return (
    <div className="space-y-1">
      <p className="text-xs font-medium text-muted-foreground">Fontes oficiais consultadas</p>
      <ul aria-label="Fontes oficiais consultadas" className="flex flex-wrap gap-1.5">
        {fontes.map((f) => (
          <li key={f.url} className="max-w-full">
            <a
              href={f.url}
              target="_blank"
              rel="noopener noreferrer"
              title={f.trecho ?? f.url}
              className="block max-w-80 truncate rounded-md border border-quente/40 bg-quente-suave px-2 py-0.5 text-xs text-quente-texto hover:underline"
            >
              {f.titulo}
            </a>
          </li>
        ))}
      </ul>
    </div>
  );
}
