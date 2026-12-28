import { useState } from "react";

import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useRelatorio } from "../api/fotografias";
import type { Relatorio } from "../api/tipos";
import { dataEHora, ESTADOS, nomeDoUsuario, numero } from "../formatacao";
import { DecisaoDaFotografia } from "./decisao-da-fotografia";
import { ProblemasPorLinha } from "./problemas-por-linha";

export function RelatorioDaFotografia({ id }: { id: string }) {
  const relatorio = useRelatorio(id);
  if (relatorio.isPending)
    return (
      <Carregando rotulo="Lendo o relatório da fotografia">
        <Esqueleto className="h-40 w-full" />
      </Carregando>
    );
  if (relatorio.isLoadingError)
    return (
      <EstadoErro mensagem={relatorio.error.message} aoTentar={() => void relatorio.refetch()} />
    );
  const r = relatorio.data;
  const f = r.fotografia;
  return (
    <div className="space-y-4">
      <AvisoDeFalha consulta={relatorio} />
      <p className="text-sm">
        <span className="font-medium">{ESTADOS[f.estado]}</span>
        {f.referencia && " · referência das consultas"}
        {f.validadaEm != null &&
          ` · validada em ${dataEHora(f.validadaEm)} por ${nomeDoUsuario(f.validadaPor, f.validadaPorNome)}`}
        {f.motivo != null && ` · motivo: ${f.motivo}`}
      </p>
      <DecisaoDaFotografia f={f} />
      <Numeros r={r} />
      <Hashes md5={f.md5} sha256={f.sha256} />
      <TabelaDasChaves chaves={r.chaves} />
      <Sanitizados linhas={r.sanitizados ?? []} />
      <ProblemasPorLinha problemas={r.problemas} />
    </div>
  );
}

function Numeros({ r }: { r: Relatorio }) {
  const f = r.fotografia;
  const itens: [string, number][] = [
    ["Linhas", f.linhas],
    ["IDs distintos", f.idsDistintos],
    ["Repetidos idênticos", r.repetidosIdenticos ?? 0],
    ["Bytes", f.tamanhoBytes],
    ["Datas lidas", r.datas?.lidas ?? 0],
    ["Datas em texto", r.datas?.emTexto ?? 0],
    ["Linhas a revisar", r.aRevisar ?? 0],
  ];
  return (
    <dl className="grid max-w-3xl grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-4">
      {itens.map(([rotulo, valor]) => (
        <div key={rotulo}>
          <dt className="text-xs text-muted-foreground">{rotulo}</dt>
          <dd className="text-sm font-medium tabular-nums">{numero(valor)}</dd>
        </div>
      ))}
    </dl>
  );
}

function Hashes({ md5, sha256 }: { md5: string; sha256: string }) {
  return (
    <dl className="space-y-1 text-sm">
      <Hash rotulo="MD5" valor={md5} />
      <Hash rotulo="SHA256" valor={sha256} />
    </dl>
  );
}

function Hash({ rotulo, valor }: { rotulo: string; valor: string }) {
  const [copiado, setCopiado] = useState(false);
  const copiar = () =>
    void navigator.clipboard.writeText(valor).then(
      () => setCopiado(true),
      () => setCopiado(false),
    );
  return (
    <div className="flex flex-wrap items-baseline gap-2">
      <dt className="w-16 text-xs text-muted-foreground">{rotulo}</dt>
      <dd className="font-mono text-xs break-all">{valor}</dd>
      <button type="button" className="text-xs underline" onClick={copiar}>
        {copiado ? "Copiado" : `Copiar ${rotulo}`}
      </button>
    </div>
  );
}

function TabelaDasChaves({ chaves }: { chaves: Relatorio["chaves"] }) {
  return (
    <table className="w-full max-w-3xl text-sm" aria-label="Chaves do arquivo">
      <thead className="text-left text-xs text-muted-foreground">
        <tr className="border-b">
          <th className="py-1 pr-3 font-medium">Chave</th>
          <th className="py-1 pr-3 text-right font-medium">Presentes</th>
          <th className="py-1 pr-3 text-right font-medium">Nulos</th>
          <th className="py-1 font-medium">Tipos</th>
        </tr>
      </thead>
      <tbody className="divide-y">
        {chaves.map((c) => (
          <tr key={c.nome}>
            <td className="py-1 pr-3 font-mono text-xs">{c.nome}</td>
            <td className="py-1 pr-3 text-right tabular-nums">{numero(c.presentes)}</td>
            <td className="py-1 pr-3 text-right tabular-nums">{numero(c.nulos)}</td>
            <td className="py-1 text-xs">
              {Object.entries(c.tipos)
                .map(([tipo, n]) => `${tipo} ${numero(n)}`)
                .join(" · ")}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function Sanitizados({ linhas }: { linhas: NonNullable<Relatorio["sanitizados"]> }) {
  if (linhas.length === 0)
    return <p className="text-sm text-muted-foreground">Nenhum campo precisou ser mascarado.</p>;
  return (
    <div className="space-y-1">
      <h4 className="text-sm font-semibold">Campos mascarados ({numero(linhas.length)})</h4>
      <ul className="max-h-48 overflow-y-auto text-sm">
        {linhas.map((s) => (
          <li key={`${s.linha}-${s.campo}`} className="tabular-nums">
            Linha {numero(s.linha)} · <span className="font-mono text-xs">{s.campo}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
