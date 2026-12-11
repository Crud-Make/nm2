import { useState, type ChangeEvent } from "react";

import { Button } from "@/ui/button";

import { AoVivo } from "./ao-vivo";

const MAX = 200 * 1024;

interface Props {
  contatoId: string;
  reuniaoId: string;
  enviando: boolean;
  erro: string | undefined;
  aoEnviar: (transcricao: string) => void;
}

// mesmo padrão da transcrição da entrevista: colar o texto do Meet ou escolher o .txt/.vtt exportado
export function Transcricao({ contatoId, reuniaoId, enviando, erro, aoEnviar }: Props) {
  const [texto, setTexto] = useState("");
  const [local, setLocal] = useState<string>();
  const ler = async (evento: ChangeEvent<HTMLInputElement>) => {
    const arquivo = evento.target.files?.[0];
    evento.target.value = "";
    if (arquivo === undefined) return;
    if (!/\.(txt|vtt)$/i.test(arquivo.name)) return setLocal("Escolha um arquivo .txt ou .vtt.");
    if (arquivo.size > MAX) return setLocal("O arquivo passa de 200 KB.");
    setLocal(undefined);
    setTexto(await arquivo.text());
  };
  const enviar = () => {
    if (texto.trim() === "") return setLocal("Cole a transcrição ou escolha um arquivo.");
    if (new Blob([texto]).size > MAX) return setLocal("A transcrição passa de 200 KB.");
    setLocal(undefined);
    aoEnviar(texto);
  };
  const aviso = local ?? erro;
  return (
    <div className="space-y-2">
      <AoVivo contatoId={contatoId} reuniaoId={reuniaoId} aoTexto={setTexto} />
      <label className="block space-y-1.5">
        <span className="text-xs text-muted-foreground">Transcrição da reunião</span>
        <textarea
          value={texto}
          onChange={(e) => setTexto(e.target.value)}
          rows={10}
          placeholder="Cole aqui o texto exportado do Meet"
          className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm"
        />
      </label>
      <div className="flex flex-wrap items-center gap-2">
        <label className="cursor-pointer text-sm underline">
          Escolher arquivo .txt ou .vtt
          <input
            type="file"
            accept=".txt,.vtt,text/plain,text/vtt"
            className="sr-only"
            onChange={(e) => void ler(e)}
          />
        </label>
        <Button disabled={enviando} onClick={enviar}>
          {enviando ? "Analisando..." : "Gerar análise"}
        </Button>
      </div>
      {aviso !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {aviso}
        </p>
      )}
    </div>
  );
}
