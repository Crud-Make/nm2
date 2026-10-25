import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useDocumentos, useModelos } from "../api/arquivos";
import { useGerarMinuta } from "../api/minutas";
import { mensagemDoPedido } from "../formatacao";

const novaChave = () => crypto.randomUUID();

// a chave vale para um envio: repetir após erro de rede reusa; depois do sucesso, outra
function usePedido(contatoId: string) {
  const gerar = useGerarMinuta();
  const [titulo, setTitulo] = useState("");
  const [instrucao, setInstrucao] = useState("");
  const [modeloId, setModeloId] = useState("");
  const [marcados, setMarcados] = useState<string[]>([]);
  const [chave, setChave] = useState(novaChave);
  const pode = titulo.trim() !== "" && !gerar.isPending;
  const limpar = () => {
    setTitulo("");
    setInstrucao("");
    setMarcados([]);
    setChave(novaChave());
  };
  const enviar = () => {
    if (!pode) return;
    const pedido = { contatoId, titulo: titulo.trim(), instrucao, documentoIds: marcados };
    const modelo = modeloId === "" ? {} : { modeloId };
    gerar.mutate({ ...pedido, ...modelo, chaveIdempotencia: chave }, { onSuccess: limpar });
  };
  const campos = { titulo, setTitulo, instrucao, setInstrucao, modeloId, setModeloId };
  return { gerar, pode, enviar, marcados, setMarcados, ...campos };
}

export function FormularioDeMinuta({ contatoId }: { contatoId: string }) {
  const p = usePedido(contatoId);
  return (
    <form
      aria-labelledby="titulo-gerar"
      className="max-w-2xl space-y-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        p.enviar();
      }}
    >
      <h2 id="titulo-gerar" className="text-base font-semibold">
        Gerar minuta
      </h2>
      <div className="space-y-1">
        <Label htmlFor="titulo-da-minuta">Título</Label>
        <Input
          id="titulo-da-minuta"
          maxLength={160}
          placeholder="Petição inicial"
          value={p.titulo}
          onChange={(e) => p.setTitulo(e.target.value)}
        />
      </div>
      <CampoDeInstrucao valor={p.instrucao} aoMudar={p.setInstrucao} />
      <EscolhaDoModelo valor={p.modeloId} aoMudar={p.setModeloId} />
      <EscolhaDosDocumentos contatoId={contatoId} marcados={p.marcados} aoMudar={p.setMarcados} />
      {p.gerar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoPedido(p.gerar.error)}
        </p>
      )}
      <Button type="submit" disabled={!p.pode}>
        {p.gerar.isPending ? "Pedindo…" : "Gerar minuta"}
      </Button>
    </form>
  );
}

function EscolhaDoModelo({ valor, aoMudar }: { valor: string; aoMudar: (id: string) => void }) {
  const modelos = useModelos();
  return (
    <div className="space-y-1">
      <Label htmlFor="modelo-da-minuta">Modelo de peça</Label>
      <select
        id="modelo-da-minuta"
        className="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm"
        value={valor}
        disabled={!modelos.isSuccess}
        onChange={(e) => aoMudar(e.target.value)}
      >
        <option value="">
          {modelos.isError ? "Não foi possível ler os modelos" : "Sem modelo (estrutura neutra)"}
        </option>
        {modelos.data?.map((m) => (
          <option key={m.id} value={m.id}>
            {m.nome}
          </option>
        ))}
      </select>
    </div>
  );
}

interface Documentos {
  contatoId: string;
  marcados: string[];
  aoMudar: (ids: string[]) => void;
}

// só os documentos prontos entram; os outros aparecem na lista de documentos com o motivo
function EscolhaDosDocumentos({ contatoId, marcados, aoMudar }: Documentos) {
  const prontos = (useDocumentos(contatoId).data ?? []).filter((d) => d.estado === "pronto");
  if (prontos.length === 0) return null;
  return (
    <fieldset className="space-y-1">
      <legend className="text-sm font-medium">Documentos que entram no contexto</legend>
      {prontos.map((d) => (
        <label key={d.id} className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={marcados.includes(d.id)}
            onChange={(e) =>
              aoMudar(e.target.checked ? [...marcados, d.id] : marcados.filter((id) => id !== d.id))
            }
          />
          {d.nomeArquivo}
        </label>
      ))}
    </fieldset>
  );
}

function CampoDeInstrucao({ valor, aoMudar }: { valor: string; aoMudar: (v: string) => void }) {
  return (
    <div className="space-y-1">
      <Label htmlFor="instrucao-da-minuta">Instrução</Label>
      <textarea
        id="instrucao-da-minuta"
        maxLength={4000}
        rows={4}
        placeholder="O que a peça pede e o que destacar do caso"
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}
