import { useState } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useModelos, useSalvarModelo } from "../api/status";
import type { DonoTipo, ModeloStatus } from "../api/tipos";

export function AplicarModelo({ aoAplicar }: { aoAplicar: (modelo: ModeloStatus) => void }) {
  const modelos = useModelos();
  if (modelos.isPending)
    return <p className="text-[13px] text-muted-foreground">Carregando templates…</p>;
  if (modelos.isError) {
    return (
      <p role="alert" className="text-[13px] text-destructive">
        Não foi possível carregar os templates.{" "}
        <button type="button" className="underline" onClick={() => void modelos.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  return (
    <label className="flex items-center gap-2 text-[13px]">
      Aplicar template
      <select
        value=""
        onChange={(e) => {
          const escolhido = modelos.data.find((m) => m.id === e.target.value);
          if (escolhido) aoAplicar(escolhido);
        }}
        className="h-8 rounded-md border border-input bg-card px-2"
      >
        <option value="">Escolher…</option>
        {modelos.data.map((m) => (
          <option key={m.id} value={m.id}>
            {m.nome}
          </option>
        ))}
      </select>
    </label>
  );
}

// salva os status já gravados no nó (não o rascunho), como o contrato pede
export function SalvarComoModelo({ donoTipo, donoId }: { donoTipo: DonoTipo; donoId: string }) {
  const salvar = useSalvarModelo();
  const [nome, setNome] = useState("");
  const enviar = () => {
    const limpo = nome.trim();
    if (limpo === "") return;
    salvar.mutate({ nome: limpo, donoTipo, donoId }, { onSuccess: () => setNome("") });
  };
  const erro = salvar.error instanceof ErroDaApi ? salvar.error.titulo : undefined;
  return (
    <div className="flex flex-col gap-1">
      <div className="flex items-center gap-2">
        <Input
          aria-label="Nome do template"
          placeholder="Nome do template"
          value={nome}
          maxLength={60}
          onChange={(e) => setNome(e.target.value)}
          className="h-8 max-w-56"
        />
        <Button
          variante="contorno"
          className="h-8"
          disabled={salvar.isPending || nome.trim() === ""}
          onClick={enviar}
        >
          Salvar como template
        </Button>
      </div>
      {salvar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {erro ?? "Não foi possível salvar o template."}
        </p>
      )}
      {salvar.isSuccess && <p className="text-xs text-texto-2">Template salvo</p>}
    </div>
  );
}
