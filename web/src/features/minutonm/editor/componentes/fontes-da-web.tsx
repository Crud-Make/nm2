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

type Julgado = NonNullable<Minuta["julgados"]>[number];

// julgados que o advogado escolheu e entraram como fonte (spec 066-A)
export function JulgadosDaMinuta({ julgados }: { julgados: Julgado[] }) {
  if (julgados.length === 0) return null;
  return (
    <details className="text-xs">
      <summary className="cursor-pointer text-muted-foreground tabular-nums">
        Veio de: jurisprudência ({julgados.length})
      </summary>
      <ul aria-label="Jurisprudência" className="mt-1 space-y-1">
        {julgados.map((j) => (
          <li key={j.link}>
            <a
              href={j.link}
              target="_blank"
              rel="noopener noreferrer"
              className="font-medium text-foreground underline underline-offset-2"
            >
              {j.tribunal} · {j.numero}
            </a>
            <p className="text-muted-foreground">{j.ementa}</p>
          </li>
        ))}
      </ul>
    </details>
  );
}
