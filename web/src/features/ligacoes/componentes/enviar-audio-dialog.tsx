import { useEffect, useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { useEnviarAudio } from "../api/ligacoes";
import { ACEITA, MENSAGEM_GRANDE, problemaDoAudio } from "../regras";

interface Props {
  contatoId: string;
  aoFechar: () => void;
}

export function EnviarAudioDialog({ contatoId, aoFechar }: Props) {
  const enviar = useEnviarAudio(contatoId);
  const { escolha, problema, aoEscolher } = useEscolha(enviar.reset);
  useFecharNoEsc(aoFechar);

  const erro = problema ?? (enviar.isError ? mensagemDoErro(enviar.error) : undefined);
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-enviar-audio"
        className="w-full max-w-sm space-y-3 rounded-lg border bg-card p-4 shadow-flutuante"
      >
        <h2 id="titulo-enviar-audio" className="text-sm font-medium">
          Enviar áudio da ligação
        </h2>
        <p className="text-xs text-muted-foreground">
          mp3, m4a, ogg, opus, wav ou webm, até 25 MB. O parecer aparece aqui quando ficar pronto.
        </p>
        <input
          type="file"
          accept={ACEITA}
          aria-label="Arquivo de áudio"
          onChange={(e) => aoEscolher(e.target.files?.[0])}
          className="block w-full text-xs"
        />
        <AvisoDeErro texto={erro} />
        <Rodape
          pendente={enviar.isPending}
          pronto={escolha !== undefined}
          aoFechar={aoFechar}
          aoEnviar={() => escolha && enviar.mutate(escolha, { onSuccess: aoFechar })}
        />
      </div>
    </div>
  );
}

function mensagemDoErro(erro: unknown): string {
  if (ehStatus(erro, 413)) return MENSAGEM_GRANDE;
  if (ehStatus(erro, 422)) return "Não consegui ler este arquivo de áudio. Confira o formato.";
  return "Não foi possível enviar o áudio. Tente de novo.";
}

function useFecharNoEsc(aoFechar: () => void) {
  useEffect(() => {
    const aoTeclar = (e: KeyboardEvent) => {
      if (e.key === "Escape") aoFechar();
    };
    window.addEventListener("keydown", aoTeclar);
    return () => window.removeEventListener("keydown", aoTeclar);
  }, [aoFechar]);
}

interface PropsDoRodape {
  pendente: boolean;
  pronto: boolean;
  aoFechar: () => void;
  aoEnviar: () => void;
}

function Rodape({ pendente, pronto, aoFechar, aoEnviar }: PropsDoRodape) {
  return (
    <div className="flex justify-end gap-2">
      <Button variante="fantasma" className="h-8" onClick={aoFechar}>
        Cancelar
      </Button>
      <Button className="h-8" disabled={!pronto || pendente} onClick={aoEnviar}>
        {pendente ? "Enviando…" : "Enviar"}
      </Button>
    </div>
  );
}

// confere o arquivo antes de enviar; a Idempotency-Key nasce com cada arquivo escolhido
function useEscolha(aoTrocar: () => void) {
  const [escolha, setEscolha] = useState<{ audio: File; chave: string } | undefined>();
  const [problema, setProblema] = useState<string | undefined>();
  const aoEscolher = (arquivo: File | undefined) => {
    aoTrocar();
    const achado = arquivo === undefined ? undefined : problemaDoAudio(arquivo);
    setProblema(achado);
    setEscolha(
      arquivo !== undefined && achado === undefined
        ? { audio: arquivo, chave: crypto.randomUUID() }
        : undefined,
    );
  };
  return { escolha, problema, aoEscolher };
}

function AvisoDeErro({ texto }: { texto: string | undefined }) {
  if (texto === undefined) return null;
  return (
    <p role="alert" className="text-xs text-destructive">
      {texto}
    </p>
  );
}
