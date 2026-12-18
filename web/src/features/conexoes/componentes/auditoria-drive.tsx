import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useAuditoriaDrive, type AuditoriaDrive } from "../api/drive-acervo";

const n = (v: number) => v.toLocaleString("pt-BR");

const SITUACAO = { pendente: "Pendente", falha: "Falha", nao_importado: "Não importado" } as const;

// spec 089, item 1: a pasta percorrida ao vivo, com subpastas, contra a base do Caco
export function AuditoriaDePasta() {
  const [pasta, setPasta] = useState("");
  const auditar = useAuditoriaDrive();
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    if (pasta.trim() !== "") auditar.mutate(pasta.trim());
  };
  return (
    <div className="space-y-3">
      <form onSubmit={enviar} className="flex max-w-2xl gap-2">
        <Input
          aria-label="Link da pasta do Drive"
          placeholder="Link ou id da pasta do Drive"
          value={pasta}
          onChange={(e) => setPasta(e.target.value)}
        />
        <Button type="submit" disabled={auditar.isPending || pasta.trim() === ""}>
          Auditar
        </Button>
      </form>
      {auditar.isPending && (
        <p role="status" className="text-sm text-muted-foreground">
          Percorrendo a pasta e as subpastas… pode levar alguns minutos.
        </p>
      )}
      {auditar.isError && (
        <p role="alert" className="text-sm text-atencao">
          {auditar.error.message}
        </p>
      )}
      {auditar.data !== undefined && <Resultado a={auditar.data} />}
    </div>
  );
}

function Resultado({ a }: { a: AuditoriaDrive }) {
  return (
    <div className="space-y-4 text-sm">
      <p>
        <span className="font-medium">{a.pasta.nome}</span>
        <span className="text-muted-foreground">
          {" "}
          · {n(a.subpastas)} subpastas · {n(a.noDrive)} arquivos no Drive
        </span>
      </p>
      {a.parcial && (
        <p role="alert" className="text-atencao">
          Contagem parcial: a auditoria parou no limite de tempo e parte da pasta não foi contada.
        </p>
      )}
      <dl className="grid max-w-2xl grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-5">
        <Numero rotulo="Indexados" valor={a.indexados} />
        <Numero rotulo="Pendentes" valor={a.pendentes} />
        <Numero rotulo="Falhas" valor={a.falhas} destaque={a.falhas > 0} />
        <Numero rotulo="Não importados" valor={a.naoImportados} destaque={a.naoImportados > 0} />
        <Numero rotulo="No Drive" valor={a.noDrive} />
      </dl>
      {a.foraDasPermitidas !== undefined && a.foraDasPermitidas > 0 && (
        <p className="text-muted-foreground">
          {n(a.foraDasPermitidas)} arquivos do Drive na base estão fora das pastas que o Caco lê.
        </p>
      )}
      <TabelaPorSubpasta linhas={a.porSubpasta} />
      <Problemas lista={a.problemas} total={a.pendentes + a.falhas + a.naoImportados} />
    </div>
  );
}

function Numero(p: { rotulo: string; valor: number; destaque?: boolean }) {
  return (
    <div>
      <dt className="text-muted-foreground">{p.rotulo}</dt>
      <dd
        className={`text-lg font-semibold tabular-nums ${p.destaque === true ? "text-atencao" : ""}`}
      >
        {n(p.valor)}
      </dd>
    </div>
  );
}

const COLUNAS_SUB = ["No Drive", "Indexados", "Pendentes", "Falhas", "Não importados"] as const;

function TabelaPorSubpasta({ linhas }: { linhas: AuditoriaDrive["porSubpasta"] }) {
  if (linhas.length === 0)
    return <p className="text-muted-foreground">A pasta não tem subpastas.</p>;
  return (
    <div className="overflow-x-auto">
      <table className="w-full max-w-3xl text-sm">
        <caption className="sr-only">Contagem por subpasta</caption>
        <thead>
          <tr className="border-b text-left text-muted-foreground">
            <th className="py-1 pr-4 font-medium">Subpasta</th>
            {COLUNAS_SUB.map((c) => (
              <th key={c} className="py-1 pl-4 text-right font-medium">
                {c}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {linhas.map((l) => (
            <tr key={l.nome} className="border-b last:border-0">
              <td className="py-1 pr-4">{l.nome}</td>
              {[l.noDrive, l.indexados, l.pendentes, l.falhas, l.naoImportados].map((v, i) => (
                <td key={COLUNAS_SUB[i]} className="py-1 pl-4 text-right tabular-nums">
                  {n(v)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Problemas({ lista, total }: { lista: AuditoriaDrive["problemas"]; total: number }) {
  if (lista.length === 0) return <p>Nenhum arquivo pendente, com falha ou fora da base.</p>;
  return (
    <div className="space-y-1">
      <h4 className="font-medium">
        Arquivos que precisam de atenção
        {total > lista.length && (
          <span className="font-normal text-muted-foreground">
            {" "}
            · mostrando {n(lista.length)} de {n(total)}
          </span>
        )}
      </h4>
      <ul className="max-h-80 divide-y overflow-y-auto border-y">
        {lista.map((p) => (
          <Problema key={p.link + p.caminho} p={p} />
        ))}
      </ul>
    </div>
  );
}

function Problema({ p }: { p: AuditoriaDrive["problemas"][number] }) {
  return (
    <li className="grid gap-x-4 py-1.5 md:grid-cols-[minmax(0,1fr)_8rem_minmax(0,14rem)_7rem]">
      <span className="truncate" title={p.caminho}>
        {p.caminho}
      </span>
      <span className={p.situacao === "falha" ? "text-atencao" : "text-muted-foreground"}>
        {SITUACAO[p.situacao]}
      </span>
      <span className="truncate text-muted-foreground" title={p.motivo}>
        {p.motivo ?? "—"}
      </span>
      <a
        href={p.link}
        target="_blank"
        rel="noopener noreferrer"
        className="text-[#0045d5] hover:underline md:text-right"
      >
        Abrir no Drive
      </a>
    </li>
  );
}
