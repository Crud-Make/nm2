import type { ResultadoCalculo } from "../../api/planilha";
import { CHIP_ATENCAO, TITULO_DE_SECAO } from "./visual";

type Criterio = ResultadoCalculo["criterios"][number];

const ENDERECO = /(https?:\/\/[^\s)]+)/g;

function rotuloDoLink(url: string): string {
  try {
    const u = new URL(url);
    return u.hostname.replace(/^www\./, "");
  } catch {
    return url;
  }
}

// a fonte oficial que vem como endereço vira link no laranja pastel (telas.md, destaque quente)
export function Fonte({ texto }: { texto: string }) {
  const partes = texto.split(ENDERECO);
  return (
    <>
      {partes.map((p, i) =>
        i % 2 === 1 ? (
          <a
            key={i}
            href={p}
            target="_blank"
            rel="noreferrer"
            title={p}
            className="[overflow-wrap:anywhere] text-quente-texto underline decoration-quente underline-offset-2 hover:decoration-2"
          >
            {rotuloDoLink(p)}
          </a>
        ) : (
          p
        ),
      )}
    </>
  );
}

// Critérios adotados em três colunas, como no Word e no PDF; depois os fundamentos
export function CriteriosAdotados({ resultado: r }: { resultado: ResultadoCalculo }) {
  if (r.criterios.length === 0 && r.fundamentos.length === 0) return null;
  return (
    <section className="min-w-0 space-y-3">
      {r.criterios.length > 0 && (
        <>
          <h3 className={TITULO_DE_SECAO}>Critérios adotados</h3>
          <div className="overflow-x-auto rounded-md border">
            <table className="w-full border-separate border-spacing-0 text-[13px]">
              <thead className="bg-(--res-cabeca) text-left text-[12px] text-texto-2">
                <tr>
                  <th scope="col" className="w-[30%] border-b px-3 py-2 font-medium">
                    Critério
                  </th>
                  <th scope="col" className="w-[35%] border-b px-3 py-2 font-medium">
                    Escolha
                  </th>
                  <th scope="col" className="border-b px-3 py-2 font-medium">
                    Fonte
                  </th>
                </tr>
              </thead>
              <tbody className="[&_td]:border-b [&_td]:border-border/50 [&_tr:last-child_td]:border-b-0">
                {r.criterios.map((c) => (
                  <LinhaDoCriterio key={c.chave} criterio={c} />
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
      <Fundamentos itens={r.fundamentos} />
    </section>
  );
}

function LinhaDoCriterio({ criterio: c }: { criterio: Criterio }) {
  return (
    <tr className="align-top">
      <td className="px-3 py-2 text-texto-2">{c.rotulo}</td>
      <td className="px-3 py-2">
        <span className="font-medium">{c.escolha}</span>
        {!c.padrao && (
          <span className={`ml-2 ${CHIP_ATENCAO}`}>
            {c.porForcaDoTitulo === true ? "fixado pelo título" : "não é o padrão"}
          </span>
        )}
      </td>
      <td className="px-3 py-2 text-muted-foreground">
        <Fonte texto={c.fonte} />
      </td>
    </tr>
  );
}

function Fundamentos({ itens }: { itens: string[] }) {
  if (itens.length === 0) return null;
  return (
    <div className="space-y-1">
      <h4 className="text-[13px] font-semibold text-texto-2">Fundamentos</h4>
      <ul className="list-disc space-y-0.5 pl-5 text-[13px] text-muted-foreground">
        {itens.map((f) => (
          <li key={f}>
            <Fonte texto={f} />
          </li>
        ))}
      </ul>
    </div>
  );
}
