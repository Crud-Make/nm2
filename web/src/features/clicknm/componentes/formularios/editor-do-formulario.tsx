import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { EscritasDoFormulario, Formulario } from "../../api/formularios";
import { ErroPerto } from "../erro-perto";
import { AbaConfigurar } from "./aba-configurar";
import { AbaMontar } from "./aba-montar";
import { AbaPrevia } from "./aba-previa";
import { AcoesDoFormulario } from "./acoes-do-formulario";
import { localizar, type ErroLocalizado } from "./erro-do-formulario";
import { paraGravar, rascunhoDe, type Rascunho } from "./modelo";

type Aba = "montar" | "configurar" | "previa";
const ABAS: { aba: Aba; rotulo: string }[] = [
  { aba: "montar", rotulo: "Montar" },
  { aba: "configurar", rotulo: "Configurar" },
  { aba: "previa", rotulo: "Pré-visualizar" },
];

interface Props {
  formulario: Formulario;
  escritas: EscritasDoFormulario;
  aoVoltar: () => void;
}

export function EditorDoFormulario({ formulario, escritas, aoVoltar }: Props) {
  const [rascunho, setRascunho] = useState<Rascunho>(() => rascunhoDe(formulario));
  const [aba, setAba] = useState<Aba>("montar");
  const { editar } = escritas;
  const sujo = mudou(rascunho, formulario);
  const erro = localizar(editar.error);
  const mudar = (mudanca: Partial<Rascunho>) => setRascunho((r) => ({ ...r, ...mudanca }));
  // o 422 leva para a aba onde está o campo
  const salvar = () =>
    editar.mutate(
      { id: formulario.id, ...paraGravar(rascunho) },
      { onError: (e) => setAba(abaDoErro(e, aba)) },
    );
  return (
    <section aria-label={`Formulário ${formulario.nome}`} className="flex max-w-3xl flex-col gap-4">
      <Topo
        nome={formulario.nome}
        sujo={sujo}
        podeSalvar={sujo && rascunho.nome.trim() !== "" && !editar.isPending}
        aoSalvar={salvar}
        aoVoltar={aoVoltar}
      />
      <AcoesDoFormulario formulario={formulario} escritas={escritas} />
      <Cabecalho rascunho={rascunho} aoMudar={mudar} />
      <ErroPerto texto={geral(erro)} />
      <Abas aba={aba} aoTrocar={setAba} />
      <div role="tabpanel" aria-label={ABAS.find((a) => a.aba === aba)?.rotulo}>
        <Aba
          aba={aba}
          formulario={formulario}
          escritas={escritas}
          rascunho={rascunho}
          erro={erro}
          aoMudar={mudar}
        />
      </div>
    </section>
  );
}

// o erro sem pergunta nem campo da config fica no topo
const geral = (erro: ErroLocalizado | undefined) =>
  erro?.pergunta === undefined && erro?.config === undefined ? erro?.texto : undefined;

function mudou(rascunho: Rascunho, formulario: Formulario) {
  return (
    JSON.stringify(paraGravar(rascunho)) !== JSON.stringify(paraGravar(rascunhoDe(formulario)))
  );
}

function abaDoErro(e: Error, atual: Aba): Aba {
  const onde = localizar(e);
  if (onde?.pergunta !== undefined) return "montar";
  if (onde?.config !== undefined) return "configurar";
  return atual;
}

interface TopoProps {
  nome: string;
  sujo: boolean;
  podeSalvar: boolean;
  aoSalvar: () => void;
  aoVoltar: () => void;
}

function Topo(p: TopoProps) {
  return (
    <header className="flex flex-wrap items-center gap-2">
      <Button variante="fantasma" className="h-8" onClick={p.aoVoltar}>
        Voltar aos formulários
      </Button>
      <h1 className="flex-1 truncate text-[15px] font-semibold">{p.nome}</h1>
      <Button className="h-8" disabled={!p.podeSalvar} onClick={p.aoSalvar}>
        {p.sujo ? "Salvar formulário" : "Salvo"}
      </Button>
    </header>
  );
}

function Abas({ aba, aoTrocar }: { aba: Aba; aoTrocar: (aba: Aba) => void }) {
  return (
    <div role="tablist" aria-label="Partes do formulário" className="flex gap-1 border-b">
      {ABAS.map((a) => (
        <button
          key={a.aba}
          type="button"
          role="tab"
          aria-selected={aba === a.aba}
          className="-mb-px border-b-2 border-transparent px-3 py-2 text-sm text-texto-2 aria-selected:border-canal-acento aria-selected:text-foreground"
          onClick={() => aoTrocar(a.aba)}
        >
          {a.rotulo}
        </button>
      ))}
    </div>
  );
}

interface AbaProps {
  aba: Aba;
  formulario: Formulario;
  escritas: EscritasDoFormulario;
  rascunho: Rascunho;
  erro: ErroLocalizado | undefined;
  aoMudar: (m: Partial<Rascunho>) => void;
}

function Aba({ aba, formulario, escritas, rascunho, erro, aoMudar }: AbaProps) {
  if (aba === "previa") return <AbaPrevia rascunho={rascunho} />;
  if (aba === "configurar") {
    return (
      <AbaConfigurar
        formulario={formulario}
        escritas={escritas}
        config={rascunho.config}
        erro={erro}
        aoMudar={(config) => aoMudar({ config })}
      />
    );
  }
  return (
    <AbaMontar
      listaId={formulario.listaId}
      perguntas={rascunho.perguntas}
      erro={erro}
      aoMudar={(perguntas) => aoMudar({ perguntas })}
    />
  );
}

function Cabecalho(p: { rascunho: Rascunho; aoMudar: (m: Partial<Rascunho>) => void }) {
  return (
    <div className="flex flex-col gap-2">
      <label className="flex flex-col gap-1 text-[13px]">
        Nome do formulário
        <Input
          value={p.rascunho.nome}
          maxLength={120}
          onChange={(e) => p.aoMudar({ nome: e.target.value })}
        />
      </label>
      <label className="flex flex-col gap-1 text-[13px]">
        Descrição (aparece no topo da página)
        <textarea
          className="min-h-16 rounded-lg border border-input bg-card px-3 py-2 text-sm"
          value={p.rascunho.descricao}
          maxLength={2000}
          onChange={(e) => p.aoMudar({ descricao: e.target.value })}
        />
      </label>
    </div>
  );
}
