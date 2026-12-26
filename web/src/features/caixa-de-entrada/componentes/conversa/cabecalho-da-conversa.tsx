import type { ConversaResumo } from "@/api/tipos";
import { ReuniaoDeVenda } from "@/features/reuniao-de-venda";

import {
  identificadorDoContato,
  nomeDoCanal,
  nomeDoContato,
} from "../../formatacao";
import { Avatar } from "../avatar";
import { IconeVoltar } from "../icones";
import { SeloDoAgente } from "../selo-do-agente";
import { Desbloquear } from "./desbloquear";
import { ArquivosDaConversa } from "./arquivos-da-conversa";
import { BotaoDeAtendimento } from "./botao-de-atendimento";
import { CpfDoContato } from "./cpf-do-contato";
import { EtiquetasDaConversa } from "./etiquetas-da-conversa";

interface Props {
  conversa: ConversaResumo;
  euId: string;
  admin: boolean;
  aoVoltar: () => void;
}

export function CabecalhoDaConversa({
  conversa,
  euId,
  admin,
  aoVoltar,
}: Props) {
  const nome = nomeDoContato(conversa);
  // as etiquetas ficam numa faixa logo abaixo da linha do contato, dentro do cabeçalho (spec 012, Tela)
  return (
    <header className="shrink-0 border-b bg-card">
      <div className="flex h-14 items-center gap-2 px-3 md:px-4">
        <button
          type="button"
          onClick={aoVoltar}
          aria-label="Voltar para a lista"
          className="grid size-10 pressionar place-items-center rounded-lg text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:hidden"
        >
          <IconeVoltar />
        </button>
        <Avatar nome={nome} canal={conversa.canal} pequeno />
        <Identificacao conversa={conversa} nome={nome} />
        {admin && conversa.clienteBloqueado === true && (
          <Desbloquear conversa={conversa} />
        )}
        {/* minutas do cliente (spec 019): a "aba" da ficha enquanto não há ficha própria */}
        <a
          href={`/minutonm?contato=${conversa.contato.id}`}
          className="hidden h-8 items-center rounded-md border px-2.5 text-[13px] font-medium hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:inline-flex"
        >
          MinutoNM
        </a>
        <ReuniaoDeVenda contatoId={conversa.contato.id} />
        <ArquivosDaConversa conversaId={conversa.id} />
        <LinkDosAtendimentos conversaId={conversa.id} />
        <BotaoDeAtendimento conversa={conversa} euId={euId} />
      </div>
      <EtiquetasDaConversa conversa={conversa} />
      {/* a key zera o campo ao trocar de contato: o CPF digitado não passa de um para outro */}
      <CpfDoContato key={conversa.contato.id} conversa={conversa} />
    </header>
  );
}

// nome, agente criado que atende (spec 029) e por onde o contato fala
function Identificacao({
  conversa,
  nome,
}: {
  conversa: ConversaResumo;
  nome: string;
}) {
  const identificador = identificadorDoContato(conversa);
  return (
    <div className="min-w-32 flex-1">
      <div className="flex min-w-0 items-center gap-2">
        <h2 title={nome} className="min-w-0 truncate text-sm font-semibold">
          {nome}
        </h2>
        {conversa.agente && <SeloDoAgente agente={conversa.agente} />}
      </div>
      <p className="truncate text-xs text-muted-foreground">
        {nomeDoCanal[conversa.canal]}
        {identificador !== undefined && ` · ${identificador}`}
      </p>
    </div>
  );
}

// o que o agente fez nesta conversa (spec 024, cenário 3); a tela Agente é outra feature: só o link
function LinkDosAtendimentos({ conversaId }: { conversaId: string }) {
  return (
    <a
      href={`/agente?aba=atendimentos&conversa=${conversaId}`}
      aria-label="Ver atendimentos desta conversa"
      className="hidden h-8 items-center rounded-md border px-2.5 text-[13px] font-medium hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:inline-flex"
    >
      Atendimentos
    </a>
  );
}
