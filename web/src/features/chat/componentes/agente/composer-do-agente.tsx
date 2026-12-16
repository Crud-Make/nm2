import { useState, type FormEvent, type KeyboardEvent, type Ref } from "react";

import { Button } from "@/ui/button";

import { useEnviarAnexo } from "../../api/anexos";
import { useEnviarTexto, type MensagemChat } from "../../api/mensagens";
import { textoDoErro } from "../../formatacao";
import { Anexar, useIdCliente } from "../composer";
import { GravadorDeAudio } from "../gravador-de-audio";
import { CartoesPendentes } from "../miniatura";
import { usePastaDoCaco } from "./pasta-do-caco";

interface Props {
  id: string;
  texto: string;
  aoEscrever: (texto: string) => void;
  aoEnviar: (m: MensagemChat) => void;
  aoGravar: () => void;
  aoVoz: () => void;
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
  const [fila, setFila] = useState<{ atual: number; arquivos: File[] }>();
  // um por um, na ordem; o tamanho quem barra é o servidor
  async function mandarDocumentos(arquivos: File[]) {
    try {
      for (const [i, arquivo] of arquivos.entries()) {
        setFila({ atual: i + 1, arquivos });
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
  fila?: { atual: number; arquivos: File[] };
  erro: Error | null;
}) {
  if (p.ouvindo || p.guardando || p.fila) {
    const guardando =
      p.fila && p.fila.arquivos.length > 1
        ? `Guardando ${p.fila.atual} de ${p.fila.arquivos.length}…`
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
      className="size-8 shrink-0 rounded-full p-0 text-base"
      disabled={desligado}
    >
      ↑
    </Button>
  );
}

function BotaoVoz({ aoClicar }: { aoClicar: () => void }) {
  return (
    <Button
      type="button"
      aria-label="Conversar por voz"
      title="Conversar por voz"
      variante="fantasma"
      className="size-8 shrink-0 rounded-full p-0"
      onClick={aoClicar}
    >
      <svg viewBox="0 0 24 24" className="size-4" fill="currentColor" aria-hidden>
        <rect x="3" y="9" width="2.5" height="6" rx="1.25" />
        <rect x="8" y="5" width="2.5" height="14" rx="1.25" />
        <rect x="13" y="7" width="2.5" height="10" rx="1.25" />
        <rect x="18" y="10" width="2.5" height="4" rx="1.25" />
      </svg>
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
  // arquivos escolhidos esperam no composer até o envio, com X para tirar
  const [pendentes, setPendentes] = useState<File[]>([]);
  const juntar = (fs: File[]) => setPendentes((atual) => [...atual, ...fs]);
  const enviar = (ev: FormEvent) => {
    ev.preventDefault();
    if (pendentes.length > 0 && fila === undefined) {
      void mandarDocumentos(pendentes);
      setPendentes([]);
    }
    mandar();
  };
  const aoTeclar = (ev: KeyboardEvent<HTMLTextAreaElement>) => {
    if (ev.key !== "Enter" || ev.shiftKey) return;
    enviar(ev);
  };
  return (
    <form
      onSubmit={enviar}
      onDragOver={(ev) => ev.preventDefault()}
      onDrop={(ev) => {
        ev.preventDefault();
        const arquivos = [...ev.dataTransfer.files];
        if (arquivos.length > 0) juntar(arquivos);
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
        <div className="min-h-[52px] rounded-3xl border bg-background p-2 shadow-sm">
        <CartoesPendentes
          arquivos={fila ? fila.arquivos : pendentes}
          aoRemover={
            fila
              ? undefined
              : (i) => setPendentes((atual) => atual.filter((_, j) => j !== i))
          }
        />
        <div className="flex items-end gap-1">
          <Anexar
            compacto
            ocupado={fila !== undefined}
            aoEscolher={(f) => juntar([f])}
            aoEscolherVarios={juntar}
          />
          <textarea
            ref={ref}
            aria-label="Mensagem"
            rows={1}
            value={p.texto}
            onChange={(ev) => p.aoEscrever(ev.target.value)}
            onKeyDown={aoTeclar}
            placeholder="Pergunte ao Caco…"
            className="field-sizing-content max-h-[12.5rem] min-h-9 flex-1 resize-none overflow-y-auto bg-transparent px-1 py-1.5 text-[15px] leading-6 outline-none"
          />
          <GravadorDeAudio
            desligado={audio.isPending}
            aoComecar={p.aoGravar}
            aoGravar={mandarAudio}
          />
          <BotaoVoz aoClicar={p.aoVoz} />
          <Enviar
            desligado={
              (p.texto.trim() === "" && pendentes.length === 0) ||
              envio.isPending
            }
          />
        </div>
        </div>
      </div>
    </form>
  );
}
