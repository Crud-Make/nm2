import type { FormEvent, KeyboardEvent, Ref } from "react";

import { Button } from "@/ui/button";

import { useEnviarAnexo } from "../../api/anexos";
import { useEnviarTexto, type MensagemChat } from "../../api/mensagens";
import { textoDoErro } from "../../formatacao";
import { Anexar, useIdCliente } from "../composer";
import { GravadorDeAudio } from "../gravador-de-audio";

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
  function mandar() {
    const limpo = p.texto.trim();
    if (limpo === "" || envio.isPending) return;
    const aoEnviado = (m: MensagemChat) => {
      ids.limpar();
      p.aoEscrever("");
      p.aoEnviar(m);
    };
    envio.mutate({ texto: limpo, idCliente: ids.para(limpo) }, { onSuccess: aoEnviado });
  }
  const audio = useEnviarAnexo(p.id);
  function mandarAudio(arquivo: File, duracaoSegundos: number) {
    const idCliente = ids.para(`a:${arquivo.name}:${arquivo.size}`);
    const aoEnviado = (m: MensagemChat) => (ids.limpar(), p.aoEnviar(m));
    audio.mutate({ arquivo, idCliente, duracaoSegundos }, { onSuccess: aoEnviado });
  }
  // documento (PDF, texto, foto) vai para a memória do escritório e o agente confirma na conversa
  const documento = useEnviarAnexo(p.id);
  function mandarDocumento(arquivo: File) {
    const idCliente = ids.para(`d:${arquivo.name}:${arquivo.size}`);
    const aoEnviado = (m: MensagemChat) => (ids.limpar(), p.aoEnviar(m));
    documento.mutate({ arquivo, idCliente }, { onSuccess: aoEnviado });
  }
  return { envio, mandar, audio, mandarAudio, documento, mandarDocumento };
}

function Situacao(p: { ouvindo: boolean; guardando: boolean; erro: Error | null }) {
  if (p.ouvindo || p.guardando) {
    return (
      <p role="status" className="mb-2 text-xs text-muted-foreground">
        {p.ouvindo ? "Ouvindo o áudio…" : "Guardando o arquivo na memória…"}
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
  const { envio, mandar, audio, mandarAudio, documento, mandarDocumento } = useEnvio(p);
  const erro = envio.error ?? audio.error ?? documento.error;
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
    <form onSubmit={enviar} className="px-3 pt-1 pb-3">
      <div className="mx-auto max-w-7xl">
        <Situacao ouvindo={audio.isPending} guardando={documento.isPending} erro={erro} />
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
          <Anexar compacto ocupado={documento.isPending} aoEscolher={mandarDocumento} />
          <GravadorDeAudio
            desligado={audio.isPending}
            aoComecar={p.aoGravar}
            aoGravar={mandarAudio}
          />
          <Enviar desligado={p.texto.trim() === "" || envio.isPending} />
        </div>
      </div>
    </form>
  );
}
