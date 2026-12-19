import { useState } from "react";

import { ErroDaApi } from "@/api/erro";
import type { ConversaResumo } from "@/api/tipos";
import { Button } from "@/ui/button";

import { useAssumir } from "../../api/atendimento";
import { tempoDeEspera } from "../../formatacao";
import { gestoDaPassagem } from "../../regras/passagem";
import { useAgora } from "./use-agora";

interface Props {
  conversa: ConversaResumo;
  euId: string;
  // última fala de texto do cliente na página já carregada
  ultimaFala: string | undefined;
}

// por que o atendimento automático passou a conversa; texto puro, link nunca vira link
export function CartaoDaPassagem({ conversa, euId, ultimaFala }: Props) {
  const [recolhido, setRecolhido] = useState(false);
  const agora = useAgora();
  if (conversa.atendimento !== "aguardando_humano" || recolhido) return null;
  const gesto = gestoDaPassagem(conversa, euId);
  return (
    <section
      aria-label="Por que a conversa passou para você"
      className="mx-auto mb-3 max-w-190 rounded-md border border-atencao/40 bg-atencao-fundo px-3 py-2.5 text-sm"
    >
      <p className="font-medium text-atencao">
        {conversa.motivo ?? "Precisa de você"}
      </p>
      {conversa.aguardandoDesde !== undefined && (
        <p className="text-xs text-texto-2">
          Espera {tempoDeEspera(conversa.aguardandoDesde, agora)}
        </p>
      )}
      {ultimaFala !== undefined && (
        <p className="mt-1.5 line-clamp-3 whitespace-pre-wrap">
          <span className="text-xs text-texto-2">Cliente escreveu: </span>
          {ultimaFala}
        </p>
      )}
      {gesto.tipo === "assumir" && <Assumir conversaId={conversa.id} />}
      {gesto.tipo === "com-outro" && (
        <p className="mt-2 text-xs text-texto-2">{gesto.nome} está atendendo</p>
      )}
      {gesto.tipo === "ver-conversa" && (
        <Button
          variante="contorno"
          className="mt-2 h-8"
          onClick={() => setRecolhido(true)}
        >
          Ver conversa
        </Button>
      )}
    </section>
  );
}

function Assumir({ conversaId }: { conversaId: string }) {
  const assumir = useAssumir(conversaId);
  const erro = assumir.error;
  return (
    <div className="mt-2 flex flex-wrap items-center gap-3">
      <Button
        className="h-8"
        disabled={assumir.isPending}
        onClick={() => assumir.mutate()}
      >
        Assumir e responder
      </Button>
      {erro !== null && (
        <p role="alert" className="text-xs text-destructive">
          {erro instanceof ErroDaApi && erro.status === 409
            ? (erro.titulo ?? "Outra pessoa já assumiu esta conversa.")
            : "Não deu certo. Tente de novo."}
        </p>
      )}
    </div>
  );
}
