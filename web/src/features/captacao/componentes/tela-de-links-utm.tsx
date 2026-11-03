import { useState } from "react";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useLinksUtm, type LinkUtm } from "../api/links-utm";
import { dataEHora } from "../formatacao";
import { Copiavel } from "./copiavel";
import { FormularioDeLinkUtm } from "./formulario-de-link-utm";

const COLUNAS = "grid gap-x-6 gap-y-1 md:grid-cols-[minmax(0,1fr)_6rem_10rem] md:items-center";

export function TelaDeLinksUtm() {
  const [gerado, setGerado] = useState<LinkUtm>();
  return (
    <div className="space-y-6">
      <div>
        <h2 className="font-semibold">Gerador de links UTM</h2>
        <p className="text-sm text-muted-foreground">
          Crie links rastreáveis que levam ao WhatsApp e gravam a origem de quem chega.
        </p>
      </div>
      <FormularioDeLinkUtm aoGerar={setGerado} />
      {gerado && <Copiavel rotulo="Link gerado" valor={gerado.url} />}
      <ListaDeLinks />
    </div>
  );
}

function ListaDeLinks() {
  const consulta = useLinksUtm();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo os links">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler os links."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return (
      <EstadoVazio titulo="Nenhum link gerado">
        Gere o primeiro acima para saber qual campanha traz cliente.
      </EstadoVazio>
    );
  }
  return (
    <section aria-label="Links gerados" className="space-y-2">
      <div className={`${COLUNAS} hidden text-xs text-muted-foreground md:grid`}>
        <span>Campanha</span>
        <span>Cliques</span>
        <span>Criado em</span>
      </div>
      <ul className="divide-y border-y">
        {consulta.data.map((link) => (
          <Linha key={link.id} link={link} />
        ))}
      </ul>
    </section>
  );
}

function Linha({ link }: { link: LinkUtm }) {
  return (
    <li className="space-y-2 py-3">
      <div className={COLUNAS}>
        <p className="truncate">
          <span className="font-medium">{link.utmCampaign}</span>{" "}
          <span className="text-sm text-muted-foreground">
            {link.utmSource} / {link.utmMedium}
          </span>
        </p>
        <p className="text-sm tabular-nums">{link.cliques}</p>
        <p className="text-sm text-muted-foreground tabular-nums">{dataEHora(link.criadoEm)}</p>
      </div>
      <Copiavel rotulo={`Link de ${link.utmCampaign}`} valor={link.url} />
    </li>
  );
}
