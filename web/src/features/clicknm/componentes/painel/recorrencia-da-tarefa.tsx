import { useState } from "react";

import { Button } from "@/ui/button";

import type { EdicaoDaTarefa } from "../../api/ficha";
import type { Recorrencia, TarefaCompleta } from "../../api/tipos";
import { Linha } from "./linha-do-campo";

type Tipo = Recorrencia["tipo"];
type Copia = NonNullable<Recorrencia["copiar"]>[number];

const TIPOS: Record<Tipo, string> = {
  diaria: "Todo dia",
  semanal: "Toda semana",
  mensal: "Todo mês",
  anual: "Todo ano",
  depois_de_fechar: "Depois de fechar",
};
const UNIDADE: Record<Tipo, string> = {
  diaria: "dia(s)",
  semanal: "semana(s)",
  mensal: "mês(es)",
  anual: "ano(s)",
  depois_de_fechar: "dia(s) depois de fechar",
};
const DIAS = ["Dom", "Seg", "Ter", "Qua", "Qui", "Sex", "Sáb"];
const COPIAS: readonly (readonly [Copia, string])[] = [
  ["descricaoRica", "Descrição"],
  ["responsaveis", "Responsáveis"],
  ["tags", "Tags"],
  ["checklists", "Checklists"],
  ["subtarefas", "Subtarefas"],
];

function ehTipo(v: string): v is Tipo {
  return v in TIPOS;
}

function alternar<T>(lista: readonly T[] | undefined, item: T): T[] {
  const atual = lista ?? [];
  return atual.includes(item) ? atual.filter((x) => x !== item) : [...atual, item];
}

interface Props {
  tarefa: TarefaCompleta;
  gravar: (corpo: EdicaoDaTarefa) => void;
}

export function RecorrenciaDaTarefa({ tarefa, gravar }: Props) {
  const [regra, setRegra] = useState<Recorrencia | undefined>(tarefa.recorrencia);
  const mudar = (parte: Partial<Recorrencia>) => setRegra((r) => r && { ...r, ...parte });
  const escolherTipo = (v: string) =>
    setRegra(ehTipo(v) ? { intervalo: 1, acao: "nova", ...regra, tipo: v } : undefined);
  const mudou = JSON.stringify(regra) !== JSON.stringify(tarefa.recorrencia);
  return (
    <Linha rotulo="Repetição">
      <div className="flex flex-col gap-2">
        <select
          aria-label="Repetição"
          value={regra?.tipo ?? ""}
          onChange={(e) => escolherTipo(e.target.value)}
          className="h-8 w-full rounded-md border border-input bg-card px-2 text-[13px]"
        >
          <option value="">Não repete</option>
          {Object.entries(TIPOS).map(([v, nome]) => (
            <option key={v} value={v}>
              {nome}
            </option>
          ))}
        </select>
        {regra !== undefined && <Detalhes regra={regra} aoMudar={mudar} />}
        {mudou && (
          <Button className="h-8 self-start" onClick={() => gravar({ recorrencia: regra ?? null })}>
            Gravar repetição
          </Button>
        )}
      </div>
    </Linha>
  );
}

function Detalhes({
  regra,
  aoMudar,
}: {
  regra: Recorrencia;
  aoMudar: (parte: Partial<Recorrencia>) => void;
}) {
  return (
    <>
      <label className="flex items-center gap-2">
        A cada
        <input
          aria-label="Intervalo"
          type="number"
          min={1}
          max={365}
          value={regra.intervalo}
          onChange={(e) =>
            aoMudar({ intervalo: Math.min(365, Math.max(1, Number(e.target.value))) })
          }
          className="h-8 w-16 rounded-md border border-input bg-card px-2 tabular-nums"
        />
        {UNIDADE[regra.tipo]}
      </label>
      {regra.tipo === "semanal" && <DiasDaSemana regra={regra} aoMudar={aoMudar} />}
      {regra.tipo === "mensal" && <DiaDoMes regra={regra} aoMudar={aoMudar} />}
      <AcaoECopia regra={regra} aoMudar={aoMudar} />
    </>
  );
}

function DiasDaSemana({
  regra,
  aoMudar,
}: {
  regra: Recorrencia;
  aoMudar: (parte: Partial<Recorrencia>) => void;
}) {
  return (
    <fieldset className="flex flex-wrap gap-2">
      <legend className="sr-only">Dias da semana</legend>
      {DIAS.map((nome, dia) => (
        <label key={nome} className="flex items-center gap-1">
          <input
            type="checkbox"
            checked={regra.dias?.includes(dia) ?? false}
            onChange={() => aoMudar({ dias: alternar(regra.dias, dia) })}
          />
          {nome}
        </label>
      ))}
    </fieldset>
  );
}

function AcaoECopia({
  regra,
  aoMudar,
}: {
  regra: Recorrencia;
  aoMudar: (parte: Partial<Recorrencia>) => void;
}) {
  return (
    <>
      <select
        aria-label="Ao fechar"
        value={regra.acao}
        onChange={(e) => aoMudar({ acao: e.target.value === "reabrir" ? "reabrir" : "nova" })}
        className="h-8 w-full rounded-md border border-input bg-card px-2"
      >
        <option value="nova">Ao fechar, criar a próxima</option>
        <option value="reabrir">Ao fechar, reabrir esta</option>
      </select>
      {regra.acao === "nova" && (
        <fieldset className="flex flex-wrap gap-2">
          <legend className="mb-1 text-xs text-muted-foreground">Levar para a próxima</legend>
          {COPIAS.map(([chave, nome]) => (
            <label key={chave} className="flex items-center gap-1">
              <input
                type="checkbox"
                checked={regra.copiar?.includes(chave) ?? false}
                onChange={() => aoMudar({ copiar: alternar(regra.copiar, chave) })}
              />
              {nome}
            </label>
          ))}
        </fieldset>
      )}
    </>
  );
}

function DiaDoMes({
  regra,
  aoMudar,
}: {
  regra: Recorrencia;
  aoMudar: (parte: Partial<Recorrencia>) => void;
}) {
  return (
    <label className="flex items-center gap-2">
      No dia
      <input
        aria-label="Dia do mês"
        type="number"
        min={1}
        max={31}
        value={regra.dia ?? ""}
        onChange={(e) => aoMudar({ dia: Math.min(31, Math.max(1, Number(e.target.value))) })}
        className="h-8 w-16 rounded-md border border-input bg-card px-2 tabular-nums"
      />
    </label>
  );
}
