import { cn } from "cn";
import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import {
  type Area,
  useCriarMaterial,
  useEnviarArquivo,
} from "../api/conhecimento";
import { mensagemDoErro } from "../formatacao";
import { CampoNome, CampoQuemConsulta, CampoTexto } from "./campos";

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
  const [arquivos, setArquivos] = useState<File[]>([]);
  const [soDirecao, setSoDirecao] = useState(false);
  const [areas, setAreas] = useState<Area[]>([]);
  const [fila, setFila] = useState<{ atual: number; total: number }>();
  const criar = useCriarMaterial();
  const enviarArquivo = useEnviarArquivo();
  const salvando = criar.isPending || fila !== undefined;
  // vários arquivos: cada um leva o próprio nome; um só usa o nome digitado, se houver
  const completo =
    modo === "arquivo"
      ? arquivos.length > 0
      : nome.trim() !== "" && texto.trim() !== "";
  async function enviarTodos() {
    try {
      for (const [i, arquivo] of arquivos.entries()) {
        setFila({ atual: i + 1, total: arquivos.length });
        const proprio = arquivo.name.replace(/\.[^.]+$/, "");
        const n =
          arquivos.length === 1 && nome.trim() !== "" ? nome.trim() : proprio;
        await enviarArquivo.mutateAsync({
          nome: n,
          arquivo,
          restritaDirecao: soDirecao,
          areas: soDirecao ? [] : areas,
        });
      }
      aoFechar();
    } catch {
      // o erro fica em enviarArquivo.error e aparece no formulário
    } finally {
      setFila(undefined);
    }
  }
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    if (modo === "arquivo") return void enviarTodos();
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
    setArquivos,
    soDirecao,
    setSoDirecao,
    areas,
    setAreas,
    fila,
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
        <>
          <CampoArquivo aoEscolher={r.setArquivos} />
          <CampoQuemConsulta
            id="novo-acesso"
            soDirecao={r.soDirecao}
            aoMudarDirecao={r.setSoDirecao}
            areas={r.areas}
            aoMudarAreas={r.setAreas}
          />
        </>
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
          {r.fila && r.fila.total > 1
            ? `Guardando ${r.fila.atual} de ${r.fila.total}…`
            : r.salvando
              ? "Salvando…"
              : "Salvar material"}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}

function CampoArquivo({ aoEscolher }: { aoEscolher: (a: File[]) => void }) {
  return (
    <div className="space-y-1">
      <Label htmlFor="novo-arquivo">Arquivos</Label>
      <p className="text-xs text-muted-foreground">
        Qualquer arquivo: PDF, Word, planilha, texto, foto, áudio. Pode escolher
        vários de uma vez. A foto é lida e o áudio é transcrito para o Caco
        consultar. PDF escaneado não serve: envie a versão com texto
        selecionável ou foto das páginas.
      </p>
      <input
        id="novo-arquivo"
        type="file"
        multiple
        className="block text-sm"
        onChange={(e) => aoEscolher(Array.from(e.target.files ?? []))}
      />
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
