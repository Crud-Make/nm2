import type { ConversaResumo } from "@/api/tipos";

import { type DuracaoSilencio, type Marca, useMarcar } from "../../api/marcas";
import { usePopover } from "../caixa-de-mensagem/use-popover";

// menu do item como no NM ONE: aparece no hover, sobre o item, sem roubar espaço do nome
export function MenuDaConversa({ conversa }: { conversa: ConversaResumo }) {
  const { aberto, area, alternar, fechar } = usePopover();
  const marcar = useMarcar();
  const opcao = (marca: Marca, ligado: boolean, rotulo: string) => (
    <button
      type="button"
      role="menuitem"
      onClick={() => {
        fechar();
        marcar.mutate({ id: conversa.id, marca, valor: !ligado });
      }}
      className="flex w-full items-center rounded-lg px-3 py-2 text-left text-sm hover:bg-pairar"
    >
      {rotulo}
    </button>
  );
  const silenciar = (duracao: DuracaoSilencio, rotulo: string) => (
    <button
      type="button"
      role="menuitem"
      onClick={() => {
        fechar();
        marcar.mutate({ id: conversa.id, marca: "silenciada", valor: true, duracao });
      }}
      className="flex w-full items-center rounded-lg px-3 py-2 text-left text-sm hover:bg-pairar"
    >
      {rotulo}
    </button>
  );
  const naoLida = conversa.naoLida || conversa.naoLidas > 0;
  return (
    <div ref={area} className="absolute top-1/2 right-1 -translate-y-1/2">
      <button
        type="button"
        aria-label="Opções da conversa"
        title="Opções da conversa"
        aria-haspopup="menu"
        aria-expanded={aberto}
        onClick={alternar}
        className="grid size-6 place-items-center rounded-md bg-card/90 text-muted-foreground opacity-0 group-hover:opacity-100 focus:opacity-100 aria-expanded:opacity-100"
      >
        <svg
          viewBox="0 0 24 24"
          className="size-3.5"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          aria-hidden
        >
          <path d="m6 9 6 6 6-6" />
        </svg>
      </button>
      {aberto && (
        <div
          role="menu"
          className="absolute top-full right-0 z-20 mt-1 w-52 rounded-xl border bg-card p-1 shadow-flutuante"
        >
          {opcao(
            "naoLida",
            naoLida,
            naoLida ? "Marcar como lida" : "Marcar como não lida",
          )}
          <hr className="my-1" />
          {opcao(
            "fixada",
            conversa.fixada,
            conversa.fixada ? "Desafixar" : "Fixar no topo",
          )}
          {opcao(
            "favorita",
            conversa.favorita,
            conversa.favorita ? "Tirar das favoritas" : "Favoritar",
          )}
          {conversa.silenciada ? (
            opcao("silenciada", true, "Reativar avisos")
          ) : (
            <>
              {silenciar("8h", "Silenciar por 8 horas")}
              {silenciar("1semana", "Silenciar por 1 semana")}
              {silenciar("sempre", "Silenciar sempre")}
            </>
          )}
          <hr className="my-1" />
          {opcao(
            "arquivada",
            conversa.arquivada,
            conversa.arquivada ? "Tirar do arquivo" : "Arquivar",
          )}
        </div>
      )}
    </div>
  );
}
