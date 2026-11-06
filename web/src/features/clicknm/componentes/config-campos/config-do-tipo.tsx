import type { ReactNode } from "react";

import type { ConfigCampo, TipoCampo } from "../../api/campos";
import type { Lista } from "../../api/tipos";
import { FormulaDoCampo } from "./formula-do-campo";
import { OpcoesDoCampo } from "./opcoes-do-campo";

const CAMPO = "h-8 rounded-md border border-input bg-card px-2 text-[13px] font-normal";

interface Props {
  tipo: TipoCampo;
  config: ConfigCampo;
  campoId: string | undefined;
  listas: readonly Lista[];
  erroDaFormula: string | undefined;
  aoMudar: (parte: ConfigCampo) => void;
}

function Rotulo({ texto, children }: { texto: string; children: ReactNode }) {
  return (
    <label className="flex flex-col gap-1 self-start text-[13px] font-medium">
      {texto}
      {children}
    </label>
  );
}

function Numero(p: {
  texto: string;
  valor: number;
  min: number;
  max: number;
  aoMudar: (n: number) => void;
}) {
  return (
    <Rotulo texto={p.texto}>
      <input
        type="number"
        min={p.min}
        max={p.max}
        value={p.valor}
        onChange={(e) => p.aoMudar(Number(e.target.value))}
        className={`${CAMPO} w-24 tabular-nums`}
      />
    </Rotulo>
  );
}

// o editor de cada tipo; tipo sem configuração não mostra nada
export function ConfigDoTipo(p: Props) {
  const { config: c, aoMudar } = p;
  switch (p.tipo) {
    case "lista_suspensa":
    case "etiquetas":
      return (
        <OpcoesDoCampo
          opcoes={c.opcoes ?? []}
          gravado={p.campoId !== undefined}
          aoMudar={(opcoes) => aoMudar({ opcoes })}
        />
      );
    case "pessoas":
      return <Varias marcado={c.varias ?? false} aoMudar={(varias) => aoMudar({ varias })} />;
    case "progresso":
      return <Modo valor={c.modo ?? "manual"} aoMudar={(modo) => aoMudar({ modo })} />;
    case "relacao":
      return (
        <ListaDaRelacao
          listas={p.listas}
          valor={c.listaId}
          aoMudar={(listaId) => aoMudar({ listaId })}
        />
      );
    case "formula":
      return (
        <FormulaDoCampo
          expressao={c.expressao ?? ""}
          campoId={p.campoId}
          erro={p.erroDaFormula}
          aoMudar={(expressao) => aoMudar({ expressao })}
        />
      );
    default:
      return <ConfigDeNumero {...p} />;
  }
}

function ConfigDeNumero({ tipo, config: c, aoMudar }: Props) {
  if (tipo === "moeda") {
    return <Moeda valor={c.moeda ?? "BRL"} aoMudar={(moeda) => aoMudar({ moeda })} />;
  }
  if (tipo === "numero") {
    const mudar = (casas: number) => aoMudar({ casas });
    return <Numero texto="Casas decimais" valor={c.casas ?? 0} min={0} max={8} aoMudar={mudar} />;
  }
  if (tipo === "avaliacao") {
    const mudar = (maximo: number) => aoMudar({ maximo });
    return <Numero texto="Nota máxima" valor={c.maximo ?? 5} min={1} max={5} aoMudar={mudar} />;
  }
  return null;
}

function Moeda({ valor, aoMudar }: { valor: string; aoMudar: (moeda: string) => void }) {
  return (
    <Rotulo texto="Moeda (código de 3 letras)">
      <input
        value={valor}
        maxLength={3}
        onChange={(e) => aoMudar(e.target.value.toUpperCase())}
        className={`${CAMPO} w-24 uppercase`}
      />
    </Rotulo>
  );
}

function Varias({ marcado, aoMudar }: { marcado: boolean; aoMudar: (varias: boolean) => void }) {
  return (
    <label className="flex items-center gap-2 text-[13px]">
      <input type="checkbox" checked={marcado} onChange={(e) => aoMudar(e.target.checked)} />
      Aceita mais de uma pessoa
    </label>
  );
}

const MODOS = [
  { valor: "manual", rotulo: "Manual" },
  { valor: "subtarefas", rotulo: "Pelas subtarefas concluídas" },
  { valor: "checklist", rotulo: "Pelos itens do checklist" },
] as const;

type ModoProgresso = ConfigCampo["modo"];

function Modo({
  valor,
  aoMudar,
}: {
  valor: ModoProgresso;
  aoMudar: (modo: ModoProgresso) => void;
}) {
  return (
    <Rotulo texto="Como o progresso anda">
      <select
        value={valor}
        onChange={(e) => aoMudar(MODOS.find((m) => m.valor === e.target.value)?.valor ?? "manual")}
        className={CAMPO}
      >
        {MODOS.map((m) => (
          <option key={m.valor} value={m.valor}>
            {m.rotulo}
          </option>
        ))}
      </select>
    </Rotulo>
  );
}

function ListaDaRelacao(p: {
  listas: readonly Lista[];
  valor: string | undefined;
  aoMudar: (listaId: string | undefined) => void;
}) {
  return (
    <Rotulo texto="Tarefas de qual lista">
      <select
        value={p.valor ?? ""}
        onChange={(e) => p.aoMudar(e.target.value === "" ? undefined : e.target.value)}
        className={CAMPO}
      >
        <option value="">Qualquer lista</option>
        {p.listas.map((l) => (
          <option key={l.id} value={l.id}>
            {l.nome}
          </option>
        ))}
      </select>
    </Rotulo>
  );
}
