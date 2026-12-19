import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useValidarAcervo, type ValidacaoFragmentos } from "../api/validacao-acervo";
import {
  Numero,
  ProblemasPorTipo,
  TabelaDeProblemas,
  contagens,
  n,
  plural,
  rotuloDoProblema,
} from "./problemas-do-acervo";

// spec 091, prova no backend: confere no PostgreSQL os trechos contra o original e contra as tarefas do ClickUp
export function ValidacaoDoAcervo() {
  const [arquivo, setArquivo] = useState("");
  const validar = useValidarAcervo();
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    validar.mutate(arquivo.trim());
  };
  return (
    <div className="space-y-3">
      <p className="text-sm text-muted-foreground">
        Sem arquivo, confere todas as fontes com tarefa e as do Drive.
      </p>
      <form onSubmit={enviar} className="flex max-w-2xl gap-2">
        <Input
          aria-label="Arquivo (parte do nome)"
          placeholder="Arquivo (parte do nome), opcional"
          maxLength={500}
          value={arquivo}
          onChange={(e) => setArquivo(e.target.value)}
        />
        <Button type="submit" disabled={validar.isPending}>
          Validar acervo
        </Button>
      </form>
      {validar.isPending && (
        <p role="status" className="text-sm text-muted-foreground">
          Conferindo os trechos gravados… pode levar até 1 minuto.
        </p>
      )}
      {validar.isError && (
        <p role="alert" className="text-sm text-atencao">
          {validar.error.message}
        </p>
      )}
      {validar.data !== undefined && <Resultado v={validar.data} arquivo={validar.variables} />}
    </div>
  );
}

function Resultado({ v, arquivo }: { v: ValidacaoFragmentos; arquivo: string }) {
  if (!v.parcial && v.fontesConferidas + v.fontesPuladas === 0)
    return (
      <p className="text-sm">
        {arquivo === ""
          ? "Nenhuma fonte com tarefa ou do Drive no acervo."
          : `Nenhuma fonte com “${arquivo}” no nome.`}
      </p>
    );
  return (
    <div className="space-y-5 text-sm">
      {v.parcial && (
        <p role="alert" className="text-atencao">
          Validação parcial: o prazo de 1 minuto acabou antes de conferir todas as fontes. Informe
          parte do nome do arquivo para conferir menos fontes de cada vez.
        </p>
      )}
      <Contagens v={v} />
      <Problemas v={v} />
      <Duplicidades d={v.duplicidades} />
      <Titulos t={v.titulos} />
    </div>
  );
}

function Contagens({ v }: { v: ValidacaoFragmentos }) {
  return (
    <div className="space-y-1">
      <dl className="grid max-w-3xl grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-5">
        <Numero rotulo="Fontes conferidas" valor={v.fontesConferidas} />
        <Numero rotulo="Fontes sem problema" valor={v.fontesOk} />
        <Numero rotulo="Fontes puladas" valor={v.fontesPuladas} />
        <Numero rotulo="Trechos" valor={v.trechos} />
        <Numero rotulo="Trechos com tarefa" valor={v.trechosComTarefa} />
      </dl>
      {v.fontesPuladas > 0 && (
        <p className="text-muted-foreground">
          Puladas: áudio, foto ou PDF digitalizado, que a validação não lê.
        </p>
      )}
    </div>
  );
}

function Problemas({ v }: { v: ValidacaoFragmentos }) {
  const fontes = v.fontes.filter((f) => contagens(f.problemas).length > 0);
  return (
    <div className="space-y-3">
      <h4 className="font-medium">Problemas por tipo</h4>
      <ProblemasPorTipo problemas={v.problemas} />
      {v.exemplos.length > 0 && (
        <div className="space-y-1">
          <h4 className="font-medium">Exemplos</h4>
          <TabelaDeProblemas lista={v.exemplos} legenda="Exemplos de problemas" />
        </div>
      )}
      {fontes.length > 0 && <FontesComProblema fontes={fontes} />}
    </div>
  );
}

const COLUNAS_FONTE = ["Trechos", "Tarefas no arquivo", "Tarefas com trecho"] as const;

function FontesComProblema({ fontes }: { fontes: ValidacaoFragmentos["fontes"] }) {
  return (
    <div className="space-y-1">
      <h4 className="font-medium">Fontes com problema</h4>
      <div className="max-h-80 overflow-auto">
        <table className="w-full text-sm">
          <caption className="sr-only">Fontes com problema</caption>
          <thead>
            <tr className="border-b text-left text-muted-foreground">
              <th className="py-1 pr-4 font-medium">Fonte</th>
              {COLUNAS_FONTE.map((c) => (
                <th key={c} className="py-1 pr-4 text-right font-medium">
                  {c}
                </th>
              ))}
              <th className="py-1 font-medium">Problemas</th>
            </tr>
          </thead>
          <tbody>
            {fontes.map((f, i) => (
              <tr key={`${f.nome}-${i}`} className="border-b align-top last:border-0">
                <td className="py-1 pr-4">{f.nome}</td>
                {[f.trechos, f.tarefasNoOriginal, f.tarefasComFragmento].map((q, j) => (
                  <td key={COLUNAS_FONTE[j]} className="py-1 pr-4 text-right tabular-nums">
                    {n(q)}
                  </td>
                ))}
                <td className="py-1">
                  {contagens(f.problemas)
                    .map(([tipo, q]) => `${rotuloDoProblema(tipo)}: ${n(q)}`)
                    .join(" · ")}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

// duplicidades e títulos valem para o escritório inteiro: o filtro de arquivo só restringe a conferência por fonte
function Duplicidades({ d }: { d: ValidacaoFragmentos["duplicidades"] }) {
  return (
    <div className="space-y-2">
      <h4 className="font-medium">
        Duplicidades entre fontes{" "}
        <span className="font-normal text-muted-foreground">· todo o acervo</span>
      </h4>
      <dl className="grid max-w-md grid-cols-2 gap-x-6 gap-y-2">
        <Numero
          rotulo="Tarefas em várias fontes"
          valor={d.tarefasEmVariasFontes}
          destaque={d.tarefasEmVariasFontes > 0}
        />
        <Numero
          rotulo="Trechos repetidos"
          valor={d.trechosRepetidos}
          destaque={d.trechosRepetidos > 0}
        />
      </dl>
      {d.exemplos.length > 0 && (
        <ul
          className="max-h-60 max-w-3xl divide-y overflow-y-auto border-y"
          aria-label="Exemplos de duplicidade"
        >
          {d.exemplos.map((e, i) => (
            <li
              key={`${e.tarefa ?? ""}-${i}`}
              className="grid gap-x-4 py-1.5 md:grid-cols-[8rem_7rem_minmax(0,1fr)]"
            >
              <span className="font-mono text-xs">{e.tarefa ?? "sem tarefa"}</span>
              <span className="tabular-nums">{plural(e.trechos, "trecho", "trechos")}</span>
              <span>{e.fontes.join(" · ")}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function Titulos({ t }: { t: ValidacaoFragmentos["titulos"] }) {
  return (
    <div className="space-y-2">
      <h4 className="font-medium">
        Títulos conferidos com o ClickUp{" "}
        <span className="font-normal text-muted-foreground">· todo o acervo</span>
      </h4>
      <dl className="grid max-w-xl grid-cols-3 gap-x-6 gap-y-2">
        <Numero rotulo="Conferidos" valor={t.conferidos} />
        <Numero rotulo="Diferentes" valor={t.diferentes} destaque={t.diferentes > 0} />
        <Numero rotulo="Sem tarefa no NM" valor={t.semTarefaNoNM} />
      </dl>
    </div>
  );
}
