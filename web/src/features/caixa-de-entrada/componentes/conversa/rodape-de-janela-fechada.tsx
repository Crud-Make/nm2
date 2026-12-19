import { useState } from "react";

import type { ConversaResumo } from "@/api/tipos";
import { Button } from "@/ui/button";

import { motivoDoEnvioBloqueado } from "../../regras/janela";
import { AvisoDeBloqueio } from "./aviso-de-bloqueio";
import { EnvioDeTemplate } from "./envio-de-template";
import type { EnvioDaConversa } from "./use-envio-da-conversa";

interface Props {
  conversa: ConversaResumo;
  envio: EnvioDaConversa;
}

// fora das 24 h só template sai; no Instagram não existe template (spec 009)
export function RodapeDeJanelaFechada({ conversa, envio }: Props) {
  const [aberto, setAberto] = useState(false);
  const comTemplate = conversa.canal === "whatsapp";
  return (
    <footer
      role="status"
      className="shrink-0 border-t bg-muted px-5 py-3 text-sm"
    >
      {conversa.clienteBloqueado === true && (
        <AvisoDeBloqueio bloqueio={envio.bloqueio} />
      )}
      <div className="flex flex-wrap items-center justify-center gap-x-4 gap-y-2 text-center text-texto-2">
        {motivoDoEnvioBloqueado(conversa.janelaAbertaAte)}
        {comTemplate && !aberto && (
          <Button onClick={() => setAberto(true)}>Enviar template</Button>
        )}
      </div>
      {comTemplate && aberto && (
        <EnvioDeTemplate
          bloqueado={conversa.clienteBloqueado === true}
          enviar={envio.enviar}
          aoFechar={() => setAberto(false)}
        />
      )}
    </footer>
  );
}
