import { useNavigate } from "@tanstack/react-router";

import { MinutasNaFicha } from "@/features/minutonm";

// a pasta do cliente recebe a aba MinutoNM pronta (uma feature não importa outra)
export function MinutasDoContato({ contatoId }: { contatoId: string }) {
  const navegar = useNavigate();
  return (
    <MinutasNaFicha
      contatoId={contatoId}
      aoAbrir={(minutaId) => void navegar({ to: "/minutas/$minutaId", params: { minutaId } })}
      aoPedirNova={() => void navegar({ to: "/minutonm", search: { contato: contatoId } })}
    />
  );
}
