import type { FormEvent, KeyboardEvent, Ref } from "react";

import { Button } from "@/ui/button";

import { useEnviarAnexo } from "../../api/anexos";
import { useEnviarTexto, type MensagemChat } from "../../api/mensagens";
import { textoDoErro } from "../../formatacao";
import { useIdCliente } from "../composer";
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
  return { envio, mandar, audio, mandarAudio };
}

function Situacao(p: { ouvindo: boolean; erro: Error | null }) {
  if (p.ouvindo) {
    return (
      <p role="status" className="mb-2 text-xs text-muted-foreground">
        Ouvindo o áudio…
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

// texto e áudio gravado; sem anexo de arquivo nem menção (spec 057; áudio pela 063)
export function ComposerDoAgente({ ref, ...p }: Props) {
  const { envio, mandar, audio, mandarAudio } = useEnvio(p);
  const erro = envio.error ?? audio.error;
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
      <div className="mx-auto max-w-3xl">
        <Situacao ouvindo={audio.isPending} erro={erro} />
        <div className="flex items-end gap-2 rounded-3xl border bg-muted/40 p-2 pl-4">
          <textarea
            ref={ref}
            aria-label="Mensagem"
            rows={1}
            maxLength={4000}
            value={p.texto}
            onChange={(ev) => p.aoEscrever(ev.target.value)}
            onKeyDown={aoTeclar}
            placeholder="Pergunte qualquer coisa"
            className="max-h-40 min-h-9 flex-1 resize-none bg-transparent py-2 text-[15px] outline-none"
          />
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
