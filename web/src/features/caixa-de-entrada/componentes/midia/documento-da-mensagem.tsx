import type { ReactNode } from "react";

import { enderecoDaMidia } from "../../api/midia";
import { extensaoDoDocumento, type Midia, tamanhoLegivel } from "../../regras/midia";
import { IconeBaixar } from "./icones-de-midia";

interface Props {
  midia: Midia;
  // sem o arquivo no servidor (enviando, baixando…), o aviso entra no lugar do baixar
  mensagemId?: string;
  aviso?: string;
}

export function DocumentoDaMensagem({ midia, mensagemId, aviso }: Props) {
  const nome = midia.nomeArquivo ?? "Documento";
  const extensao = extensaoDoDocumento(midia);
  return (
    <div className="flex w-72 max-w-full items-center gap-3 rounded-md bg-pairar p-2">
      <span
        aria-hidden
        className="grid h-10 w-8 shrink-0 place-items-center rounded-sm bg-card text-[9px] font-semibold text-texto-2 shadow-bolha"
      >
        {extensao.slice(0, 4)}
      </span>
      <div className="min-w-0 flex-1">
        <Nome nome={nome} mensagemId={mensagemId} />
        <p className="text-[11px] text-muted-foreground tabular-nums">
          {aviso ?? `${extensao} · ${tamanhoLegivel(midia.tamanho)}`}
        </p>
      </div>
      {mensagemId !== undefined && (
        <a
          href={enderecoDaMidia(mensagemId, true)}
          aria-label={`Baixar ${nome}`}
          className="grid size-8 shrink-0 place-items-center rounded-full text-texto-2 hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          <IconeBaixar />
        </a>
      )}
    </div>
  );
}

function Nome({ nome, mensagemId }: { nome: string; mensagemId?: string }): ReactNode {
  const classe = "block truncate text-sm font-medium";
  if (mensagemId === undefined) return <p className={classe}>{nome}</p>;
  return (
    <a
      href={enderecoDaMidia(mensagemId)}
      target="_blank"
      rel="noopener noreferrer"
      title={nome}
      className={`${classe} hover:underline`}
    >
      {nome}
    </a>
  );
}
