import type { Minuta } from "../api/minuta";

type Fonte = NonNullable<Minuta["fontes"]>[number];

// páginas que a redação citou (decisão 022): título com link e o trecho usado
export function FontesDaWeb({ fontes }: { fontes: Fonte[] }) {
  if (fontes.length === 0) return null;
  return (
    <details className="text-xs">
      <summary className="cursor-pointer text-muted-foreground tabular-nums">
        Fontes da web ({fontes.length})
      </summary>
      <ul aria-label="Fontes da web" className="mt-1 space-y-1">
        {fontes.map((f) => (
          <li key={f.url}>
            <a
              href={f.url}
              target="_blank"
              rel="noopener noreferrer"
              className="font-medium text-foreground underline underline-offset-2"
            >
              {f.titulo}
            </a>
            {f.trecho !== undefined && (
              <p className="text-muted-foreground">“{f.trecho}”</p>
            )}
          </li>
        ))}
      </ul>
    </details>
  );
}
