import { useRef, useState } from "react";

import { Button } from "@/ui/button";

import {
  janelaFechada,
  recusaPorJanela,
  textoDoEnvio,
  useConversa,
  useEnviarMensagem,
} from "../../api/parecer";
import type { Template } from "./painel-do-contato";

interface Props {
  inicial: string;
  conversaId?: string;
  template: Template;
}

export function MensagemSugerida({ inicial, conversaId, template }: Props) {
  const { texto, mudar, enviar, envio } = useEnvioSugerido(inicial, conversaId);
  const conversa = useConversa(conversaId);
  const fechada = conversa.data !== undefined && janelaFechada(conversa.data);
  return (
    <section className="space-y-2">
      <label htmlFor="mensagem-sugerida" className="text-xs font-medium text-muted-foreground">
        Mensagem sugerida
      </label>
      <Caixa texto={texto} aoMudar={mudar} />
      <div className="flex items-center gap-3">
        <Button
          className="h-8"
          disabled={
            conversaId === undefined ||
            fechada ||
            texto.trim() === "" ||
            envio.isPending ||
            envio.isSuccess
          }
          onClick={enviar}
        >
          {envio.isPending ? "Enviando" : "Enviar mensagem"}
        </Button>
        <Retorno estado={envio.status} erro={envio.error} />
      </div>
      {conversaId !== undefined && (fechada || recusaPorJanela(envio.error)) && (
        <OfertaDeTemplate conversaId={conversaId} template={template} />
      )}
    </section>
  );
}

// fora das 24 h só template sai; o painel oferece como a caixa (spec 036, item 27)
function OfertaDeTemplate({
  conversaId,
  template: Escolher,
}: {
  conversaId: string;
  template: Template;
}) {
  const [aberto, setAberto] = useState(false);
  if (!aberto) {
    return (
      <Button variante="contorno" className="h-8" onClick={() => setAberto(true)}>
        Enviar template
      </Button>
    );
  }
  return <Escolher conversaId={conversaId} aoFechar={() => setAberto(false)} />;
}

function useEnvioSugerido(inicial: string, conversaId: string | undefined) {
  const [texto, setTexto] = useState(inicial);
  const envio = useEnviarMensagem();
  // a mesma chave enquanto o texto não muda: repetir o envio não manda duas vezes (spec 036, item 35)
  const chave = useRef(crypto.randomUUID());
  const mudar = (novo: string) => {
    setTexto(novo);
    chave.current = crypto.randomUUID();
    envio.reset();
  };
  const enviar = () => {
    if (conversaId === undefined) return;
    envio.mutate({ conversaId, texto: texto.trim(), chave: chave.current });
  };
  return { texto, mudar, enviar, envio };
}

function Retorno({ estado, erro }: { estado: string; erro: unknown }) {
  if (estado === "success")
    return (
      <p role="status" className="text-xs text-texto-2">
        Mensagem enviada.
      </p>
    );
  if (estado === "error")
    return (
      <p role="alert" className="text-xs text-destructive">
        {textoDoEnvio(erro)}
      </p>
    );
  return null;
}

function Caixa(p: { texto: string; aoMudar: (texto: string) => void }) {
  return (
    <textarea
      id="mensagem-sugerida"
      value={p.texto}
      onChange={(evento) => p.aoMudar(evento.target.value)}
      placeholder="Sem mensagem sugerida. Escreva a sua."
      rows={4}
      className="w-full resize-y rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
    />
  );
}
