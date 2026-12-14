import type { ComponentType } from "react";

import { EstadoVazio } from "@/ui/estado";

import type { Pasta } from "../api/pasta";

interface Props {
  pasta: Pasta;
  minutas: ComponentType<{ contatoId: string }>;
}

// as minutas de cada contato ligado; a lista vem da rota (spec 019, uma feature não importa outra)
export function AbaMinutoNM({ pasta, minutas: Minutas }: Props) {
  if (pasta.contatos.length === 0) {
    return (
      <EstadoVazio titulo="Nenhum contato ligado">
        Ligue o contato do WhatsApp em Dados Pessoais para pedir e ver as
        minutas aqui.
      </EstadoVazio>
    );
  }
  const varios = pasta.contatos.length > 1;
  return (
    <div className="space-y-6 py-2">
      {pasta.contatos.map((c) => (
        <section
          key={c.id}
          aria-label={`Minutas de ${c.nome}`}
          className="space-y-2"
        >
          {varios && (
            <h3 className="text-xs font-medium text-muted-foreground">
              {c.nome}
            </h3>
          )}
          <Minutas contatoId={c.id} />
        </section>
      ))}
    </div>
  );
}
