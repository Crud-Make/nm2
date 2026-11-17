import type { FormEvent, KeyboardEvent, Ref } from "react";

import { Button } from "@/ui/button";

import { useEnviarTexto, type MensagemChat } from "../../api/mensagens";
import { textoDoErro } from "../../formatacao";
import { useIdCliente } from "../composer";

interface Props {
  id: string;
  texto: string;
  aoEscrever: (texto: string) => void;
  aoEnviar: (m: MensagemChat) => void;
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
  return { envio, mandar };
}

// só texto: a conversa do agente não tem anexo, áudio nem menção (spec 057)
export function ComposerDoAgente({ ref, ...p }: Props) {
  const { envio, mandar } = useEnvio(p);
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
      {envio.error !== null && (
        <p role="alert" className="mb-2 text-xs text-destructive">
          {textoDoErro(envio.error, "A mensagem não foi enviada. Tente de novo.")}
        </p>
      )}
      <div className="flex items-end gap-2">
        <textarea
          ref={ref}
          aria-label="Mensagem"
          rows={1}
          maxLength={4000}
          value={p.texto}
          onChange={(ev) => p.aoEscrever(ev.target.value)}
          onKeyDown={aoTeclar}
          placeholder="Pergunte ou peça uma tarefa..."
          className="max-h-32 min-h-9 flex-1 resize-none rounded-md border bg-background px-3 py-2 text-sm"
        />
        <Button type="submit" className="h-9" disabled={p.texto.trim() === "" || envio.isPending}>
          Enviar mensagem
        </Button>
      </div>
    </form>
  );
}
