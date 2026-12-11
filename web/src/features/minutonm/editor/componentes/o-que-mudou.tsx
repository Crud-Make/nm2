import { cn } from "cn";

import type { AlteracaoMolde, Minuta } from "../api/minuta";

// minuta Molde: o que a geração trocou no .docx do modelo, na ordem do documento (spec 056, item 13)
// depois de salvar no editor (versão 2+), a lista não descreve mais o texto: fica só o aviso
export function OQueMudou({ minuta }: { minuta: Minuta }) {
  if (minuta.versaoAtual > 1) {
    return (
      <p role="note" className="text-sm text-atencao">
        A lista do que mudou vale para a versão gerada; o .docx agora sai sem a
        formatação do modelo.
      </p>
    );
  }
  return <ListaDoQueMudou minuta={minuta} />;
}

function ListaDoQueMudou({ minuta }: { minuta: Minuta }) {
  const alteracoes = minuta.alteracoesMolde ?? [];
  const conferir = alteracoes.filter((a) => a.conferir).length;
  return (
    <section aria-labelledby="titulo-o-que-mudou" className="space-y-2">
      <h2 id="titulo-o-que-mudou" className="text-sm font-semibold">
        O que mudou
      </h2>
      {alteracoes.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          Nenhum trecho do modelo foi trocado.
        </p>
      ) : (
        <>
          <p className="text-xs text-muted-foreground tabular-nums">
            {alteracoes.length} {alteracoes.length === 1 ? "trecho" : "trechos"}
            {conferir > 0 && ` · ${conferir} para conferir`}
          </p>
          <ol className="space-y-2">
            {alteracoes.map((a, i) => (
              <Alteracao key={`${a.paragrafo}-${i}`} alteracao={a} />
            ))}
          </ol>
        </>
      )}
    </section>
  );
}

// "conferir": a troca não foi feita (tabela, campo, trecho não achado) e o original ficou marcado
function Alteracao({ alteracao }: { alteracao: AlteracaoMolde }) {
  const { paragrafo, antes, depois, conferir } = alteracao;
  return (
    <li
      className={cn(
        "space-y-1 border-l-2 py-0.5 pl-2 text-sm",
        conferir ? "border-atencao bg-atencao-fundo" : "border-border",
      )}
    >
      <p className="text-xs text-muted-foreground tabular-nums">
        Parágrafo {paragrafo}
        {conferir && (
          <span className="ml-2 font-medium text-atencao">Conferir</span>
        )}
      </p>
      {conferir ? (
        <>
          <p>{antes}</p>
          <p className="text-atencao">
            Não deu para trocar com segurança; o trecho ficou marcado
            [CONFERIR]. Sugerido: {depois}
          </p>
        </>
      ) : (
        <>
          <p className="text-muted-foreground line-through">{antes}</p>
          <p>{depois}</p>
        </>
      )}
    </li>
  );
}
