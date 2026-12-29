import type { ReactNode } from "react";

import { LinkDoCaco } from "./link-do-caco";

// markdown mínimo das respostas do Caco, só elementos React (sem HTML cru): **negrito**, *itálico*, [link](http... ou /caminho do sistema),
// títulos #, listas - e 1., parágrafos. shortcut: sem tabela, código nem lista aninhada; trocar por biblioteca se precisar
const INLINE =
  /\*\*(.+?)\*\*|\*(.+?)\*|_(.+?)_|\[([^\]]+)\]\(\s*(https?:\/\/[^\s)]+|\/(?![/\\])[^\s)]*)\s*\)/g;

export function inline(texto: string): ReactNode[] {
  const out: ReactNode[] = [];
  let ultimo = 0;
  for (const m of texto.matchAll(INLINE)) {
    const i = m.index;
    if (i > ultimo) out.push(texto.slice(ultimo, i));
    const k = `${i}`;
    if (m[1] !== undefined) out.push(<strong key={k}>{inline(m[1])}</strong>);
    else if (m[2] !== undefined || m[3] !== undefined)
      out.push(<em key={k}>{m[2] ?? m[3]}</em>);
    else
      out.push(
        <LinkDoCaco key={k} href={m[5]} className="underline">
          {m[4]}
        </LinkDoCaco>,
      );
    ultimo = i + m[0].length;
  }
  if (ultimo < texto.length) out.push(texto.slice(ultimo));
  return out;
}

type Bloco =
  | { tipo: "titulo"; nivel: number; texto: string }
  | { tipo: "lista"; ordenada: boolean; itens: string[] }
  | { tipo: "paragrafo"; linhas: string[] };

function blocos(texto: string): Bloco[] {
  const out: Bloco[] = [];
  for (const linha of texto.split("\n")) {
    const t = linha.trim();
    const ultimo = out.at(-1);
    const titulo = /^(#{1,6})\s+(.*)$/.exec(t);
    const item = /^(?:([-*•])|\d+[.)])\s+(.*)$/.exec(t);
    if (t === "") out.push({ tipo: "paragrafo", linhas: [] });
    else if (titulo)
      out.push({ tipo: "titulo", nivel: (titulo[1] ?? "").length, texto: titulo[2] ?? "" });
    else if (item) {
      const ordenada = item[1] === undefined;
      if (ultimo?.tipo === "lista" && ultimo.ordenada === ordenada)
        ultimo.itens.push(item[2] ?? "");
      else out.push({ tipo: "lista", ordenada, itens: [item[2] ?? ""] });
    } else if (ultimo?.tipo === "paragrafo") ultimo.linhas.push(t);
    else out.push({ tipo: "paragrafo", linhas: [t] });
  }
  return out.filter((b) => b.tipo !== "paragrafo" || b.linhas.length > 0);
}

export function Markdown({ texto }: { texto: string }) {
  return (
    <div className="space-y-3 break-words">
      {blocos(texto).map((b, i) => {
        if (b.tipo === "titulo")
          return (
            <p
              key={i}
              className={
                b.nivel <= 2 ? "text-xl font-semibold" : "font-semibold"
              }
            >
              {inline(b.texto)}
            </p>
          );
        if (b.tipo === "lista") {
          const Lista = b.ordenada ? "ol" : "ul";
          return (
            <Lista
              key={i}
              className={b.ordenada ? "list-decimal pl-6" : "list-disc pl-6"}
            >
              {b.itens.map((it, j) => (
                <li key={j}>{inline(it)}</li>
              ))}
            </Lista>
          );
        }
        return (
          <p key={i}>
            {b.linhas.map((l, j) => (
              <span key={j}>
                {j > 0 && <br />}
                {inline(l)}
              </span>
            ))}
          </p>
        );
      })}
    </div>
  );
}
