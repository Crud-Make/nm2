import { useState, type ChangeEvent } from "react";

import { Button } from "@/ui/button";

import { useGravarTranscricao } from "../api/entrevistas";
import { TRANSCRICAO_MAX } from "../formatacao";
import { mensagemDaAcao } from "../mensagens";

const FALHA = "Não foi possível gravar a transcrição. Tente de novo.";

export function Transcricao({ id, gravada }: { id: string; gravada: boolean }) {
  const gravar = useGravarTranscricao(id);
  const [texto, setTexto] = useState("");
  const [local, setLocal] = useState<string>();
  const lerArquivo = async (arquivo: File) => {
    if (!/\.(txt|vtt)$/i.test(arquivo.name)) return setLocal("Escolha um arquivo .txt ou .vtt.");
    if (arquivo.size > TRANSCRICAO_MAX) return setLocal("O arquivo passa de 200 KB.");
    setLocal(undefined);
    setTexto(await arquivo.text());
  };
  const enviar = () => {
    if (texto.trim() === "") return setLocal("Cole a transcrição ou escolha um arquivo.");
    if (new Blob([texto]).size > TRANSCRICAO_MAX) return setLocal("A transcrição passa de 200 KB.");
    setLocal(undefined);
    gravar.mutate(texto, { onSuccess: () => setTexto("") });
  };
  const erro = local ?? (gravar.isError ? mensagemDaAcao(gravar.error, FALHA) : undefined);
  return (
    <div className="space-y-2">
      {gravada && (
        <p className="text-sm text-muted-foreground">
          Transcrição gravada. Gravar outra substitui a atual e a avaliação precisa ser pedida de
          novo.
        </p>
      )}
      <Texto valor={texto} aoMudar={setTexto} />
      <div className="flex flex-wrap items-center gap-2">
        <EscolherArquivo aoLer={lerArquivo} />
        <Button disabled={gravar.isPending} onClick={enviar}>
          {gravar.isPending ? "Gravando..." : "Gravar transcrição"}
        </Button>
      </div>
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
    </div>
  );
}

function EscolherArquivo({ aoLer }: { aoLer: (arquivo: File) => Promise<void> }) {
  const escolher = (evento: ChangeEvent<HTMLInputElement>) => {
    const arquivo = evento.target.files?.[0];
    evento.target.value = "";
    if (arquivo !== undefined) void aoLer(arquivo);
  };
  return (
    <label className="cursor-pointer text-sm underline">
      Escolher arquivo .txt ou .vtt
      <input
        type="file"
        accept=".txt,.vtt,text/plain,text/vtt"
        className="sr-only"
        onChange={escolher}
      />
    </label>
  );
}

function Texto({ valor, aoMudar }: { valor: string; aoMudar: (texto: string) => void }) {
  return (
    <label className="block space-y-1.5">
      <span className="text-xs text-muted-foreground">Transcrição</span>
      <textarea
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
        rows={5}
        placeholder="Cole aqui o texto exportado do Meet ou do Teams"
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm"
      />
    </label>
  );
}
