import type { ReactNode } from "react";

import type { Relatorio as DadosDoRelatorio } from "../../api/importacoes";
import { rotuloDoItem } from "./textos";

const LISTA =
  "flex flex-col text-[13px] [&>li]:flex [&>li]:min-h-7 [&>li]:items-center [&>li]:gap-2";

export function Relatorio({ relatorio: r }: { relatorio: DadosDoRelatorio }) {
  return (
    <section aria-label="Relatório" className="flex flex-col gap-5">
      <Contagens contagens={r.contagens} />
      <Falhas relatorio={r} />
      <PessoasSemPar pessoas={r.pessoasSemPar} />
      {r.camposSemPar.length > 0 && (
        <Bloco titulo="Campos sem tipo equivalente">
          <ul className={LISTA}>
            {r.camposSemPar.map((c) => (
              <li key={`${c.nome}:${c.tipo}`}>
                <span>{c.nome}</span>
                <span className="text-muted-foreground">{c.tipo}</span>
              </li>
            ))}
          </ul>
        </Bloco>
      )}
      {r.automacoes.length > 0 && (
        <Bloco titulo="Automações para recriar">
          <ul className={LISTA}>
            {r.automacoes.map((a) => (
              <li key={a}>{a}</li>
            ))}
          </ul>
        </Bloco>
      )}
      <AindaNaoImportado {...r.aindaNaoImportado} />
    </section>
  );
}

function Contagens({ contagens }: { contagens: DadosDoRelatorio["contagens"] }) {
  const linhas = Object.entries(contagens);
  if (linhas.length === 0) {
    return <p className="text-[13px] text-muted-foreground">Nada foi importado.</p>;
  }
  return (
    <table className="w-full max-w-md text-[13px]">
      <thead>
        <tr className="h-7 border-b text-xs text-muted-foreground">
          <th className="text-left font-normal">Tipo</th>
          <th className="text-right font-normal">Importados</th>
          <th className="text-right font-normal">Atualizados</th>
        </tr>
      </thead>
      <tbody>
        {linhas.map(([tipo, c]) => (
          <tr key={tipo} className="h-7 border-b last:border-b-0">
            <th scope="row" className="text-left font-normal text-texto-2">
              {rotuloDoItem(tipo)}
            </th>
            <td className="text-right tabular-nums">{c.importados}</td>
            <td className="text-right tabular-nums">{c.atualizados}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function Bloco({ titulo, children }: { titulo: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <h3 className="text-[13px] font-semibold">{titulo}</h3>
      {children}
    </div>
  );
}

function Numero({ rotulo, valor }: { rotulo: string; valor: number }) {
  return (
    <li className="max-w-xs justify-between">
      <span>{rotulo}</span>
      <span className="tabular-nums">{valor}</span>
    </li>
  );
}

function Falhas({ relatorio: r }: { relatorio: DadosDoRelatorio }) {
  if (r.falhas.length === 0) return null;
  const resto = (r.falhasTotal ?? r.falhas.length) - r.falhas.length;
  return (
    <Bloco titulo="Não importados">
      <ul className={LISTA}>
        {r.falhas.map((f) => (
          <li key={`${f.tipo}:${f.idExterno}`}>
            <span className="text-muted-foreground">{rotuloDoItem(f.tipo)}</span>
            <span className="min-w-0 truncate">{f.nome ?? f.idExterno}</span>
            <span className="text-muted-foreground">— {f.motivo}</span>
          </li>
        ))}
      </ul>
      {resto > 0 && <p className="text-[13px] text-muted-foreground">e mais {resto}</p>}
    </Bloco>
  );
}

function PessoasSemPar({ pessoas }: { pessoas: DadosDoRelatorio["pessoasSemPar"] }) {
  if (pessoas.length === 0) return null;
  return (
    <Bloco titulo="Pessoas sem par na equipe">
      <p className="text-[13px] text-muted-foreground">
        Ficaram fora de responsáveis e observadores: convide para a equipe e rode de novo.
      </p>
      <ul className={LISTA}>
        {pessoas.map((p) => (
          <li key={`${p.nome}:${p.email ?? ""}`}>
            <span>{p.nome}</span>
            {p.email !== undefined && <span className="text-muted-foreground">{p.email}</span>}
          </li>
        ))}
      </ul>
    </Bloco>
  );
}

function AindaNaoImportado({ tempoLancado, metas }: DadosDoRelatorio["aindaNaoImportado"]) {
  if (tempoLancado + metas === 0) return null;
  return (
    <Bloco titulo="Ainda não importado">
      <p className="text-[13px] text-muted-foreground">
        O ClickNM ainda não tem tempo lançado nem metas; rodar de novo depois traz.
      </p>
      <ul className={LISTA}>
        <Numero rotulo="Tempo lançado" valor={tempoLancado} />
        <Numero rotulo="Metas" valor={metas} />
      </ul>
    </Bloco>
  );
}
