import type { ReactNode } from "react";

import { Markdown } from "./markdown";

// o bloco que o servidor põe no fim da resposta (acervo/fontes.go); aceita o último item ainda chegando
const FONTES = /(?:^|\n\n)\*\*Fontes consultadas\*\*((?:\n- .+)+)(?:\n- ?)?\s*$/;

// [abrir no NM](/tarefas?...), [abrir no ClickUp](https://...) e endereço solto; o resto fica literal (nome com _ ou *)
const LINK = /\[([^\]]+)\]\((https?:\/\/[^\s)]+|\/(?!\/)[^\s)]+)\)|https?:\/\/\S+/g;

function comLinks(item: string): ReactNode[] {
  const out: ReactNode[] = [];
  let ultimo = 0;
  for (const m of item.matchAll(LINK)) {
    out.push(
      item.slice(ultimo, m.index),
      <a
        key={m.index}
        href={m[2] ?? m[0]}
        target="_blank"
        rel="noreferrer"
        className="break-all underline"
      >
        {m[1] ?? m[0]}
      </a>,
    );
    ultimo = m.index + m[0].length;
  }
  out.push(item.slice(ultimo));
  return out;
}

// a resposta do Caco com as fontes do fim recolhidas: quem quiser conferir abre
export function RespostaDoCaco({ texto }: { texto: string }) {
  const bloco = FONTES.exec(texto);
  if (bloco === null) return <Markdown texto={texto} />;
  const itens = (bloco[1] ?? "").split("\n- ").slice(1);
  return (
    <>
      <Markdown texto={texto.slice(0, bloco.index)} />
      <details className="mt-2 text-xs text-muted-foreground">
        <summary className="w-fit cursor-pointer py-1 tabular-nums">Fontes ({itens.length})</summary>
        <ul className="list-disc space-y-1 pl-5 break-words">
          {itens.map((item, i) => (
            <li key={i}>{comLinks(item)}</li>
          ))}
        </ul>
      </details>
    </>
  );
}
