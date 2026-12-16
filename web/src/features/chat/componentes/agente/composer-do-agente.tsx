import { useState, type FormEvent, type KeyboardEvent, type Ref } from "react";

import { Button } from "@/ui/button";

import { useEnviarAnexo } from "../../api/anexos";
import { useEnviarTexto, type MensagemChat } from "../../api/mensagens";
import { textoDoErro } from "../../formatacao";
import { Anexar, useIdCliente } from "../composer";
import { GravadorDeAudio } from "../gravador-de-audio";
import { ConversaPorVoz } from "./conversa-por-voz";
import { usePastaDoCaco } from "./pasta-do-caco";

interface Props {
  id: string;
  texto: string;
  aoEscrever: (texto: string) => void;
  aoEnviar: (m: MensagemChat) => void;
  aoGravar: () => void;
  ref: Ref<HTMLTextAreaElement>;
}

function useEnvio(p: Omit<Props, "ref">) {
  const envio = useEnviarTexto(p.id);
  const ids = useIdCliente();
  const pastaClienteId = usePastaDoCaco();
  function mandar() {
    const limpo = p.texto.trim();
    if (limpo === "" || envio.isPending) return;
    const aoEnviado = (m: MensagemChat) => {
      ids.limpar();
      p.aoEscrever("");
      p.aoEnviar(m);
    };
    envio.mutate(
      { texto: limpo, idCliente: ids.para(limpo), pastaClienteId },
      { onSuccess: aoEnviado },
    );
  }
  const audio = useEnviarAnexo(p.id);
  function mandarAudio(arquivo: File, duracaoSegundos: number) {
    const idCliente = ids.para(`a:${arquivo.name}:${arquivo.size}`);
    const aoEnviado = (m: MensagemChat) => (ids.limpar(), p.aoEnviar(m));
    audio.mutate(
      { arquivo, idCliente, duracaoSegundos, pastaClienteId },
      { onSuccess: aoEnviado },
    );
  }
  // documento (PDF, texto, foto) vai para a memória do escritório e o agente confirma na conversa
  const documento = useEnviarAnexo(p.id);
  const [fila, setFila] = useState<{ atual: number; total: number }>();
  // um por um, na ordem; o tamanho quem barra é o servidor
  async function mandarDocumentos(arquivos: File[]) {
    try {
      for (const [i, arquivo] of arquivos.entries()) {
        setFila({ atual: i + 1, total: arquivos.length });
        const idCliente = ids.para(`d:${arquivo.name}:${arquivo.size}`);
        const m = await documento.mutateAsync({
          arquivo,
          idCliente,
          pastaClienteId,
        });
        ids.limpar();
        p.aoEnviar(m);
      }
    } catch {
      // o erro fica em documento.error e aparece na Situacao
    } finally {
      setFila(undefined);
    }
  }
  return {
    envio,
    mandar,
    audio,
    mandarAudio,
    documento,
    fila,
    mandarDocumentos,
  };
}

function Situacao(p: {
  ouvindo: boolean;
  guardando: boolean;
  fila?: { atual: number; total: number };
  erro: Error | null;
}) {
  if (p.ouvindo || p.guardando || p.fila) {
    const guardando =
      p.fila && p.fila.total > 1
        ? `Guardando ${p.fila.atual} de ${p.fila.total}…`
        : "Guardando o arquivo na memória…";
    return (
      <p role="status" className="mb-2 text-xs text-muted-foreground">
        {p.ouvindo ? "Ouvindo o áudio…" : guardando}
      </p>
    );
  }
  if (p.erro === null) return null;
  return (
    <p role="alert" className="mb-2 text-xs text-destructive">
      {textoDoErro(p.erro, "A mensagem não foi enviada. Tente de novo.")}
    </p>
  );
}

function Enviar({ desligado }: { desligado: boolean }) {
  return (
    <Button
      type="submit"
      aria-label="Enviar mensagem"
      className="size-9 shrink-0 rounded-full p-0 text-base"
      disabled={desligado}
    >
      ↑
    </Button>
  );
}

// texto, áudio gravado (063) e documento para a memória do escritório; sem menção (spec 057)
export function ComposerDoAgente({ ref, ...p }: Props) {
  const {
    envio,
    mandar,
    audio,
    mandarAudio,
    documento,
    fila,
    mandarDocumentos,
  } = useEnvio(p);
  const erro = envio.error ?? audio.error ?? documento.error;
  const [voz, setVoz] = useState(false);
  const enviar = (ev: FormEvent) => {
    ev.preventDefault();
    mandar();
  };
  const aoTeclar = (ev: KeyboardEvent<HTMLTextAreaElement>) => {
    if (ev.key !== "Enter" || ev.shiftKey) return;
    ev.preventDefault();
    mandar();
  };
  return (
    <form
      onSubmit={enviar}
      onDragOver={(ev) => ev.preventDefault()}
      onDrop={(ev) => {
        ev.preventDefault();
        const arquivos = [...ev.dataTransfer.files];
        if (arquivos.length > 0 && fila === undefined)
          void mandarDocumentos(arquivos);
      }}
      className="mx-auto w-full max-w-3xl px-3 pt-1 pb-3"
    >
      <div className="mx-auto max-w-7xl">
        <Situacao
          ouvindo={audio.isPending}
          guardando={documento.isPending}
          fila={fila}
          erro={erro}
        />
        <div className="flex items-end gap-2 rounded-3xl border bg-muted/40 p-2 pl-4">
          <textarea
            ref={ref}
            aria-label="Mensagem"
            rows={3}
            maxLength={4000}
            value={p.texto}
            onChange={(ev) => p.aoEscrever(ev.target.value)}
            onKeyDown={aoTeclar}
            placeholder="Pergunte ao Caco…"
            className="max-h-72 min-h-24 flex-1 resize-none bg-transparent py-2 text-lg leading-relaxed outline-none"
          />
          <Anexar
            compacto
            ocupado={fila !== undefined}
            aoEscolher={(f) => void mandarDocumentos([f])}
            aoEscolherVarios={(fs) => void mandarDocumentos(fs)}
          />
          <Button
            type="button"
            variante="fantasma"
            aria-label="Conversar por voz"
            title="Conversar por voz"
            className="size-9 shrink-0 rounded-full p-0"
            onClick={() => (p.aoGravar(), setVoz(true))}
          >
            <svg viewBox="0 0 24 24" className="size-5" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <path d="M4 10v4M8 6v12M12 3v18M16 7v10M20 10v4" />
            </svg>
          </Button>
          <GravadorDeAudio
            desligado={audio.isPending}
            aoComecar={p.aoGravar}
            aoGravar={mandarAudio}
          />
          <Enviar desligado={p.texto.trim() === "" || envio.isPending} />
        </div>
      </div>
      {voz && <ConversaPorVoz id={p.id} aoFechar={() => setVoz(false)} />}
    </form>
  );
}
