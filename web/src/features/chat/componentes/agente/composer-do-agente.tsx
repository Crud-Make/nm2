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
    <form onSubmit={enviar} className="border-t p-3">
      <Situacao ouvindo={audio.isPending} erro={erro} />
      {/* no celular o campo ocupa a linha toda e os botões vão embaixo */}
      <div className="flex flex-wrap items-end justify-end gap-2 sm:flex-nowrap">
        <textarea
          ref={ref}
          aria-label="Mensagem"
          rows={1}
          maxLength={4000}
          value={p.texto}
          onChange={(ev) => p.aoEscrever(ev.target.value)}
          onKeyDown={aoTeclar}
          placeholder="Pergunte ou peça uma tarefa..."
          className="max-h-32 min-h-9 basis-full resize-none rounded-md border bg-background px-3 py-2 text-sm sm:flex-1 sm:basis-0"
        />
        <GravadorDeAudio
          desligado={audio.isPending}
          aoComecar={p.aoGravar}
          aoGravar={mandarAudio}
        />
        <Button type="submit" className="h-9" disabled={p.texto.trim() === "" || envio.isPending}>
          Enviar mensagem
        </Button>
      </div>
    </form>
  );
}
