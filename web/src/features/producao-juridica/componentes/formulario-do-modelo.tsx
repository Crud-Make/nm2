import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useMarcadores, useSalvarModelo } from "../api/modelos";
import type { CorpoModeloProducao, ModeloProducao, TipoProducao } from "../api/tipos";
import { AREAS_JURIDICAS, CAMPO, CATEGORIAS_DOCUMENTO, CATEGORIAS_PETICAO } from "./constantes";
import { Janela } from "./janela";

interface Props {
  tipoInicial: TipoProducao;
  modelo?: ModeloProducao;
  aoFechar: () => void;
}

function inicial(tipo: TipoProducao, m?: ModeloProducao): CorpoModeloProducao {
  return {
    tipo: m?.tipo ?? tipo,
    area: m?.area ?? "",
    categoria: m?.categoria ?? "",
    nome: m?.nome ?? "",
    descricao: m?.descricao ?? "",
    palavrasChave: m?.palavrasChave ?? "",
    conteudo: m?.conteudo ?? "",
  };
}

// campos vazios não vão; área só vale para petição (como no NM ONE)
function limpar(c: CorpoModeloProducao): CorpoModeloProducao {
  const opcional = (v?: string) => (v?.trim() ? v.trim() : undefined);
  return {
    tipo: c.tipo,
    categoria: c.categoria,
    nome: c.nome.trim(),
    conteudo: c.conteudo,
    area: c.tipo === "peticao" ? opcional(c.area) : undefined,
    descricao: opcional(c.descricao),
    palavrasChave: opcional(c.palavrasChave),
  };
}

function faltando(c: CorpoModeloProducao): string | null {
  if (!c.nome.trim()) return "Dê um nome ao modelo.";
  if (!c.categoria) return "Selecione a categoria.";
  if (!c.conteudo?.trim()) return "O conteúdo do modelo não pode ficar vazio.";
  return null;
}

export function FormularioDoModelo({ tipoInicial, modelo, aoFechar }: Props) {
  const [campos, setCampos] = useState(() => inicial(tipoInicial, modelo));
  const [aviso, setAviso] = useState<string | null>(null);
  const salvar = useSalvarModelo();
  const mudar = (m: Partial<CorpoModeloProducao>) => setCampos((c) => ({ ...c, ...m }));
  const enviar = () => {
    const problema = faltando(campos);
    setAviso(problema);
    if (problema) return;
    salvar.mutate({ id: modelo?.id, corpo: limpar(campos) }, { onSuccess: aoFechar });
  };
  return (
    <Janela titulo={modelo ? "Editar Modelo" : "Novo Modelo"} aoFechar={aoFechar}>
      {!modelo && (
        <EscolhaDoTipo tipo={campos.tipo} aoMudar={(tipo) => mudar({ tipo, categoria: "" })} />
      )}
      <CamposDoModelo campos={campos} mudar={mudar} />
      {(aviso ?? salvar.isError) && (
        <p role="alert" className="mt-3 text-sm text-destructive">
          {aviso ?? "Não foi possível salvar o modelo. Confira os campos e tente de novo."}
        </p>
      )}
      <div className="flex justify-end gap-2 pt-4">
        <Button variante="contorno" onClick={aoFechar}>
          Cancelar
        </Button>
        <Button onClick={enviar} disabled={salvar.isPending}>
          {modelo ? "Salvar alterações" : "Criar modelo"}
        </Button>
      </div>
    </Janela>
  );
}

function EscolhaDoTipo({
  tipo,
  aoMudar,
}: {
  tipo: TipoProducao;
  aoMudar: (t: TipoProducao) => void;
}) {
  const opcoes: [TipoProducao, string][] = [
    ["peticao", "Modelo de Petição"],
    ["documento", "Documento Jurídico"],
  ];
  return (
    <div className="mb-4 flex gap-2">
      {opcoes.map(([valor, rotulo]) => (
        <button
          key={valor}
          type="button"
          aria-pressed={tipo === valor}
          onClick={() => aoMudar(valor)}
          className={`flex-1 rounded-md border px-3 py-2 text-sm ${tipo === valor ? "border-primary bg-primary text-primary-foreground" : "text-muted-foreground hover:bg-pairar"}`}
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}

interface CamposProps {
  campos: CorpoModeloProducao;
  mudar: (m: Partial<CorpoModeloProducao>) => void;
}

function CamposDoModelo({ campos, mudar }: CamposProps) {
  const categorias = campos.tipo === "peticao" ? CATEGORIAS_PETICAO : CATEGORIAS_DOCUMENTO;
  const peticao = campos.tipo === "peticao";
  return (
    <div className="grid grid-cols-2 gap-4">
      <Campo id="modelo-nome" rotulo="Nome do modelo *" largo>
        <Input
          id="modelo-nome"
          name="nome"
          value={campos.nome}
          onChange={(e) => mudar({ nome: e.target.value })}
          placeholder="Ex: Petição Inicial — Salário-Maternidade Rural"
        />
      </Campo>
      {peticao && (
        <Campo id="modelo-area" rotulo="Área jurídica">
          <Seletor
            id="modelo-area"
            valor={campos.area ?? ""}
            opcoes={AREAS_JURIDICAS}
            aoMudar={(area) => mudar({ area })}
          />
        </Campo>
      )}
      <Campo id="modelo-categoria" rotulo="Categoria *" largo={!peticao}>
        <Seletor
          id="modelo-categoria"
          valor={campos.categoria}
          opcoes={categorias}
          aoMudar={(categoria) => mudar({ categoria })}
        />
      </Campo>
      <CamposDeTexto campos={campos} mudar={mudar} />
    </div>
  );
}

function CamposDeTexto({ campos, mudar }: CamposProps) {
  return (
    <>
      <Campo id="modelo-descricao" rotulo="Descrição da finalidade" largo>
        <Input
          id="modelo-descricao"
          name="descricao"
          value={campos.descricao ?? ""}
          onChange={(e) => mudar({ descricao: e.target.value })}
          placeholder="Quando usar este modelo"
        />
      </Campo>
      <Campo id="modelo-palavras" rotulo="Palavras-chave" largo>
        <Input
          id="modelo-palavras"
          name="palavrasChave"
          value={campos.palavrasChave ?? ""}
          onChange={(e) => mudar({ palavrasChave: e.target.value })}
          placeholder="separadas por vírgula"
        />
      </Campo>
      <Campo id="modelo-conteudo" rotulo="Conteúdo do modelo *" largo>
        <textarea
          id="modelo-conteudo"
          name="conteudo"
          value={campos.conteudo ?? ""}
          onChange={(e) => mudar({ conteudo: e.target.value })}
          className="min-h-[260px] w-full rounded-lg border border-input bg-card p-3 font-mono text-xs"
          placeholder="Escreva o texto do modelo. Use {{cliente_nome}}, {{processo_numero}} etc. para os campos que devem ser preenchidos automaticamente."
        />
        <ListaDeMarcadores />
      </Campo>
    </>
  );
}

function ListaDeMarcadores() {
  const consulta = useMarcadores();
  if (consulta.isPending)
    return <p className="text-[11px] text-muted-foreground">Lendo os marcadores…</p>;
  if (consulta.isError)
    return <p className="text-[11px] text-destructive">Não foi possível ler os marcadores.</p>;
  return (
    <p className="text-[11px] text-muted-foreground">
      Placeholders disponíveis: {consulta.data.map((m) => `{{${m.chave}}}`).join(", ")}
    </p>
  );
}

function Campo({
  id,
  rotulo,
  largo = false,
  children,
}: {
  id: string;
  rotulo: string;
  largo?: boolean;
  children: ReactNode;
}) {
  return (
    <div className={`space-y-1.5 ${largo ? "col-span-2" : ""}`}>
      <Label htmlFor={id} className="text-xs text-muted-foreground">
        {rotulo}
      </Label>
      {children}
    </div>
  );
}

function Seletor({
  id,
  valor,
  opcoes,
  aoMudar,
}: {
  id: string;
  valor: string;
  opcoes: readonly string[];
  aoMudar: (v: string) => void;
}) {
  return (
    <select
      id={id}
      name={id}
      value={valor}
      onChange={(e) => aoMudar(e.target.value)}
      className={CAMPO}
    >
      <option value="">Selecionar...</option>
      {opcoes.map((o) => (
        <option key={o} value={o}>
          {o}
        </option>
      ))}
    </select>
  );
}
