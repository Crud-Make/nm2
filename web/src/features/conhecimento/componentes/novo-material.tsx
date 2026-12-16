import { cn } from "cn";
import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import { useCriarMaterial, useEnviarArquivo } from "../api/conhecimento";
import {
  EXTENSOES,
  LIMITE_MB,
  mensagemDoErro,
  problemaDoArquivo,
} from "../formatacao";
import { CampoNome, CampoTexto } from "./campos";

type Modo = "faq" | "texto" | "arquivo";

const MODOS: { id: Modo; rotulo: string }[] = [
  { id: "faq", rotulo: "Colar perguntas" },
  { id: "texto", rotulo: "Colar texto" },
  { id: "arquivo", rotulo: "Enviar arquivo" },
];

function useRascunho(aoFechar: () => void) {
  const [modo, setModo] = useState<Modo>("faq");
  const [nome, setNome] = useState("");
  const [texto, setTexto] = useState("");
  const [arquivo, setArquivo] = useState<File | undefined>();
  const criar = useCriarMaterial();
  const enviarArquivo = useEnviarArquivo();
  const salvando = criar.isPending || enviarArquivo.isPending;
  const erroDoArquivo =
    arquivo === undefined ? undefined : problemaDoArquivo(arquivo);
  const completo =
    nome.trim() !== "" &&
    (modo === "arquivo"
      ? arquivo !== undefined && erroDoArquivo === undefined
      : texto.trim() !== "");
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    if (modo === "arquivo") {
      if (arquivo !== undefined)
        enviarArquivo.mutate(
          { nome: nome.trim(), arquivo },
          { onSuccess: aoFechar },
        );
      return;
    }
    const tipo = modo === "faq" ? "faq" : "documento";
    criar.mutate({ nome: nome.trim(), tipo, texto }, { onSuccess: aoFechar });
  }
  const erro = modo === "arquivo" ? enviarArquivo.error : criar.error;
  return {
    modo,
    setModo,
    nome,
    setNome,
    texto,
    setTexto,
    setArquivo,
    erroDoArquivo,
    completo,
    salvando,
    salvar,
    erro,
  };
}

export function NovoMaterial({ aoFechar }: { aoFechar: () => void }) {
  const r = useRascunho(aoFechar);
  return (
    <form
      onSubmit={r.salvar}
      aria-label="Novo material"
      className="max-w-2xl space-y-4 border-b pb-6"
    >
      <SeletorDeModo modo={r.modo} aoMudar={r.setModo} />
      <CampoNome id="novo-nome" valor={r.nome} aoMudar={r.setNome} />
      {r.modo === "arquivo" ? (
        <CampoArquivo erro={r.erroDoArquivo} aoEscolher={r.setArquivo} />
      ) : (
        <CampoTexto
          id="novo-texto"
          rotulo={r.modo === "faq" ? "Perguntas" : "Texto"}
          valor={r.texto}
          faq={r.modo === "faq"}
          aoMudar={r.setTexto}
        />
      )}
      {r.erro !== null && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(
            r.erro,
            "Não foi possível salvar o material. Tente de novo.",
          )}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={!r.completo || r.salvando}>
          {r.salvando ? "Salvando…" : "Salvar material"}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}

function CampoArquivo({
  erro,
  aoEscolher,
}: {
  erro?: string;
  aoEscolher: (a: File | undefined) => void;
}) {
  return (
    <div className="space-y-1">
      <Label htmlFor="novo-arquivo">Arquivo</Label>
      <p className="text-xs text-muted-foreground">
        PDF, MD, TXT, foto ou áudio de até {LIMITE_MB} MB. A foto é lida e o
        áudio é transcrito para o Caco consultar. PDF escaneado não serve: envie
        a versão com texto selecionável ou foto das páginas.
      </p>
      <input
        id="novo-arquivo"
        type="file"
        accept={EXTENSOES.join(",")}
        className="block text-sm"
        onChange={(e) => aoEscolher(e.target.files?.[0])}
      />
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
    </div>
  );
}

function SeletorDeModo({
  modo,
  aoMudar,
}: {
  modo: Modo;
  aoMudar: (m: Modo) => void;
}) {
  return (
    <div
      role="radiogroup"
      aria-label="Como incluir"
      className="flex flex-wrap gap-1"
    >
      {MODOS.map((m) => (
        <button
          key={m.id}
          type="button"
          role="radio"
          aria-checked={modo === m.id}
          onClick={() => aoMudar(m.id)}
          className={cn(
            "h-8 rounded-md px-3 text-sm",
            modo === m.id
              ? "bg-pairar font-medium text-foreground"
              : "text-texto-2 hover:bg-pairar",
          )}
        >
          {m.rotulo}
        </button>
      ))}
    </div>
  );
}
