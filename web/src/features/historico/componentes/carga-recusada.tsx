import type { RelatorioRejeitado } from "../api/tipos";
import { numero } from "../formatacao";
import { ProblemasPorLinha } from "./problemas-por-linha";

// 422: o servidor não gravou nada; só o que calculou sobre os bytes e os problemas (spec 094, Fase 2, item 5)
export function CargaRecusada({ r }: { r: RelatorioRejeitado }) {
  const a = r.arquivo;
  return (
    <div role="alert" className="space-y-2">
      <p className="text-sm font-medium text-destructive">Arquivo recusado; nada foi gravado.</p>
      <p className="text-sm">
        {numero(r.problemas.length)} problema(s) no arquivo. Corrija e carregue de novo.
      </p>
      <dl className="space-y-1 text-sm" aria-label="Valores calculados sobre o arquivo">
        <Linha rotulo="Tamanho" valor={`${numero(a.tamanhoBytes)} bytes`} />
        <Linha rotulo="Linhas" valor={numero(a.linhas)} />
        {r.repetidosIdenticos !== undefined && (
          <Linha rotulo="Repetidos idênticos" valor={numero(r.repetidosIdenticos)} />
        )}
        <Linha rotulo="MD5" valor={a.md5} mono />
        <Linha rotulo="SHA256" valor={a.sha256} mono />
      </dl>
      <ProblemasPorLinha problemas={r.problemas} />
    </div>
  );
}

function Linha({ rotulo, valor, mono }: { rotulo: string; valor: string; mono?: boolean }) {
  return (
    <div className="flex flex-wrap items-baseline gap-2">
      <dt className="w-36 text-xs text-muted-foreground">{rotulo}</dt>
      <dd className={mono === true ? "font-mono text-xs break-all" : "tabular-nums"}>{valor}</dd>
    </div>
  );
}
