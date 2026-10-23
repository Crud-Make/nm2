import type { ConversaResumo } from "@/api/tipos";

import { identificadorDoContato, nomeDoCanal, nomeDoContato } from "../../formatacao";
import { Avatar } from "../avatar";
import { IconeVoltar } from "../icones";
import { Desbloquear } from "./desbloquear";
import { BotaoDeAtendimento } from "./botao-de-atendimento";

interface Props {
  conversa: ConversaResumo;
  euId: string;
  admin: boolean;
  aoVoltar: () => void;
}

export function CabecalhoDaConversa({ conversa, euId, admin, aoVoltar }: Props) {
  const nome = nomeDoContato(conversa);
  const identificador = identificadorDoContato(conversa);
  return (
    <header className="flex h-16 shrink-0 items-center gap-3 border-b bg-card px-3 md:px-5">
      <button
        type="button"
        onClick={aoVoltar}
        aria-label="Voltar para a lista"
        className="grid size-10 pressionar place-items-center rounded-lg text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:hidden"
      >
        <IconeVoltar />
      </button>
      <Avatar nome={nome} canal={conversa.canal} pequeno />
      <div className="min-w-0 flex-1">
        <h2 className="truncate text-[15px] font-semibold">{nome}</h2>
        <p className="truncate text-xs text-muted-foreground">
          {nomeDoCanal[conversa.canal]}
          {identificador !== undefined && ` · ${identificador}`}
        </p>
      </div>
      {admin && conversa.clienteBloqueado === true && <Desbloquear conversa={conversa} />}
      <BotaoDeAtendimento conversa={conversa} euId={euId} />
    </header>
  );
}
