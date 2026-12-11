import { Fragment } from "react";

import type { Apontamento } from "../api/revisoes";

const GRUPOS: { tipo: Apontamento["tipo"]; titulo: string }[] = [
  { tipo: "citacao", titulo: "Citações" },
  { tipo: "argumento", titulo: "Argumento" },
  { tipo: "forma", titulo: "Forma" },
];

const CONFERIR = /(\[CONFERIR[^\]]*\])/;

// [CONFERIR] destacado: a citação precisa de pesquisa antes de assinar
function ComConferir({ texto }: { texto: string }) {
  return texto.split(CONFERIR).map((parte, i) =>
    CONFERIR.test(parte) ? (
      <mark key={i} className="rounded-sm bg-atencao-fundo px-0.5 text-atencao">
        {parte}
      </mark>
    ) : (
      <Fragment key={i}>{parte}</Fragment>
    ),
  );
}

export function Apontamentos({ itens }: { itens: Apontamento[] }) {
  if (itens.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        A revisão não achou nada a apontar.
      </p>
    );
  }
  return (
    <div className="space-y-4">
      {GRUPOS.map(({ tipo, titulo }) => {
        const doTipo = itens.filter((a) => a.tipo === tipo);
        if (doTipo.length === 0) return null;
        return (
          <section key={tipo} aria-label={titulo} className="space-y-2">
            <h4 className="text-sm font-semibold">
              {titulo}{" "}
              <span className="text-muted-foreground tabular-nums">
                ({doTipo.length})
              </span>
            </h4>
            <ul className="space-y-2">
              {doTipo.map((a, i) => (
                <li key={i} className="border-l-2 border-border pl-3 text-sm">
                  <p className="text-texto-2 italic">“{a.trecho}”</p>
                  <p>
                    <ComConferir texto={a.comentario} />
                  </p>
                </li>
              ))}
            </ul>
          </section>
        );
      })}
    </div>
  );
}
