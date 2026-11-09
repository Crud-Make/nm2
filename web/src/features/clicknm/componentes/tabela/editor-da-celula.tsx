import { useRef, type KeyboardEvent } from "react";

import type { EdicaoDaTarefa } from "../../api/ficha";
import type { Prioridade, TarefaNaLista } from "../../api/tipos";
import type { ColunaVisualizacao } from "../../api/visualizacoes";
import { doCampo, paraCampo } from "../../datas";
import { ordenarStatus } from "../../regras";
import { ROTULO_DA_PRIORIDADE } from "../../rotulos";
import { comoNumero, comoTexto } from "../campos/valores";
import type { DadosDoNo } from "../visualizacoes/use-dados-do-no";
import type { Edicao } from "./colunas-da-tabela";

export interface PropsDoEditor {
  tarefa: TarefaNaLista;
  coluna: ColunaVisualizacao | undefined;
  edicao: Edicao;
  dados: DadosDoNo;
  // o PATCH da tarefa, o PUT do lugar e a gravação do campo ficam na tabela, que mostra o erro perto
  aoMudar: (corpo: EdicaoDaTarefa) => void;
  aoMover: (statusId: string) => void;
  aoGravarCampo: (campoId: string, valor: unknown) => void;
  aoFechar: () => void;
}

const CLASSE = "h-7 w-full rounded-md border border-input bg-card px-2 text-xs";

// Enter grava, Esc desiste, sair do campo grava; a tecla não chega à navegação da grade
function Entrada(p: {
  rotulo: string;
  tipo?: string;
  inicial: string;
  aoGravar: (v: string) => void;
  aoFechar: () => void;
}) {
  const desistiu = useRef(false);
  const tecla = (e: KeyboardEvent<HTMLInputElement>) => {
    e.stopPropagation();
    if (e.key === "Enter") e.currentTarget.blur();
    if (e.key === "Escape") {
      desistiu.current = true;
      e.currentTarget.blur();
    }
  };
  return (
    <input
      autoFocus
      aria-label={p.rotulo}
      type={p.tipo ?? "text"}
      defaultValue={p.inicial}
      onKeyDown={tecla}
      onBlur={(e) => {
        if (!desistiu.current && e.currentTarget.value !== p.inicial)
          p.aoGravar(e.currentTarget.value);
        p.aoFechar();
      }}
      className={CLASSE}
    />
  );
}

function Escolha(p: {
  rotulo: string;
  valor: string;
  opcoes: readonly { id: string; nome: string }[];
  aoEscolher: (v: string) => void;
  aoFechar: () => void;
}) {
  return (
    <select
      autoFocus
      aria-label={p.rotulo}
      value={p.valor}
      onKeyDown={(e) => {
        e.stopPropagation();
        if (e.key === "Escape" || e.key === "Enter") p.aoFechar();
      }}
      onChange={(e) => {
        p.aoEscolher(e.target.value);
        p.aoFechar();
      }}
      onBlur={p.aoFechar}
      className={CLASSE}
    >
      {p.opcoes.map((o) => (
        <option key={o.id} value={o.id}>
          {o.nome}
        </option>
      ))}
    </select>
  );
}

const PRIORIDADES = (["urgente", "alta", "media", "baixa"] as const).map((id) => ({
  id,
  nome: ROTULO_DA_PRIORIDADE[id],
}));

// a linha troca só o principal (o primeiro) e mantém os demais, como a ficha mantém a lista inteira
export function trocarPrincipal(resto: readonly string[], v: string): string[] {
  const outros = resto.filter((id) => id !== v);
  return v === "" ? outros : [v, ...outros];
}

// nome e prazo se digitam; prioridade, responsável e status se escolhem
function entradaDe({ tarefa: t, edicao, aoMudar }: PropsDoEditor) {
  if (edicao === "nome") {
    const aoGravar = (v: string) => v.trim() !== "" && aoMudar({ descricao: v.trim() });
    return { rotulo: `Nome de ${t.descricao}`, inicial: t.descricao, aoGravar };
  }
  if (edicao !== "prazo") return undefined;
  return {
    rotulo: `Prazo de ${t.descricao}`,
    tipo: "date",
    inicial: paraCampo(t.prazo, false),
    aoGravar: (v: string) => aoMudar({ prazo: doCampo(v, false), prazoComHora: false }),
  };
}

function escolhaDe({ tarefa: t, edicao, dados, aoMudar, aoMover }: PropsDoEditor) {
  if (edicao === "prioridade") {
    const aoEscolher = (v: string) => {
      const x = PRIORIDADES.find((o) => o.id === v);
      if (x) aoMudar({ prioridade: x.id satisfies Prioridade });
    };
    return {
      rotulo: `Prioridade de ${t.descricao}`,
      valor: t.prioridade,
      opcoes: PRIORIDADES,
      aoEscolher,
    };
  }
  if (edicao === "responsavel") {
    const [principal = "", ...resto] = (t.responsaveis ?? []).map((r) => r.id);
    return {
      rotulo: `Responsável de ${t.descricao}`,
      valor: principal,
      opcoes: [
        { id: "", nome: resto.length > 0 ? "Tirar o principal" : "Sem responsável" },
        ...dados.equipe,
      ],
      aoEscolher: (v: string) => aoMudar({ responsavelIds: trocarPrincipal(resto, v) }),
    };
  }
  if (edicao !== "status") return undefined;
  const opcoes = ordenarStatus(dados.statusDaLista.get(t.listaId ?? "") ?? dados.status);
  return { rotulo: `Status de ${t.descricao}`, valor: t.statusId, opcoes, aoEscolher: aoMover };
}

export function EditorDaCelula(p: PropsDoEditor) {
  if (p.edicao === "campo") return <EditorDoCampo {...p} />;
  const entrada = entradaDe(p);
  if (entrada !== undefined) return <Entrada {...entrada} aoFechar={p.aoFechar} />;
  const escolha = escolhaDe(p);
  return escolha === undefined ? null : <Escolha {...escolha} aoFechar={p.aoFechar} />;
}

function EditorDoCampo(p: PropsDoEditor) {
  const campoId = p.coluna?.campoId ?? "";
  const campo = p.dados.nomes.campos.get(campoId);
  const valor = p.tarefa.campos?.find((v) => v.campoId === campoId)?.valor;
  const moeda = campo?.tipo === "moeda";
  const numerico = moeda || campo?.tipo === "numero";
  const n = comoNumero(valor);
  const inicial = numerico
    ? n === undefined
      ? ""
      : String(moeda ? n / 100 : n)
    : comoTexto(valor);
  const paraValor = (v: string) => {
    if (v === "") return null;
    if (!numerico) return v;
    const lido = Number(v.replace(",", "."));
    return moeda ? Math.round(lido * 100) : lido;
  };
  return (
    <Entrada
      rotulo={`${campo?.nome ?? "Campo"} de ${p.tarefa.descricao}`}
      tipo={numerico ? "number" : "text"}
      inicial={inicial}
      aoGravar={(v) => p.aoGravarCampo(campoId, paraValor(v))}
      aoFechar={p.aoFechar}
    />
  );
}
