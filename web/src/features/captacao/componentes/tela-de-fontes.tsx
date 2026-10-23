import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useFontes, type FonteDeLead } from "../api/fontes";
import { dataEHora } from "../formatacao";
import { DetalheDaFonte } from "./detalhe-da-fonte";
import { FormularioDeFonte } from "./formulario-de-fonte";

const COLUNAS = "grid gap-x-6 gap-y-1 md:grid-cols-[minmax(0,1fr)_8rem_11rem_8rem] md:items-center";

export function TelaDeFontes({ admin }: { admin: boolean }) {
  const consulta = useFontes();
  const [criando, setCriando] = useState(false);
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2 className="font-semibold">Fontes de leads</h2>
        {admin && !criando && <Button onClick={() => setCriando(true)}>Nova fonte</Button>}
      </div>
      {criando && <FormularioDeFonte aoFechar={() => setCriando(false)} />}
      {consulta.isPending ? (
        <Carregando rotulo="Lendo as fontes">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler as fontes de leads."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <EstadoVazio titulo="Nenhuma fonte de leads">
          {admin
            ? "Crie a primeira para receber leads do site ou de outro sistema."
            : "Peça a um admin para criar a primeira."}
        </EstadoVazio>
      ) : (
        <Lista fontes={consulta.data} admin={admin} />
      )}
    </div>
  );
}

interface PropsDaLinha {
  fonte: FonteDeLead;
  admin: boolean;
  aberta: boolean;
  aoAlternar: () => void;
}

function Linha({ fonte, admin, aberta, aoAlternar }: PropsDaLinha) {
  return (
    <li className="py-3">
      <div className={COLUNAS}>
        <p className="truncate font-medium">{fonte.nome}</p>
        <p className="flex items-center gap-2 text-sm">
          <span
            aria-hidden
            className={`size-2 rounded-full ${fonte.ativa ? "bg-canal-acento" : "bg-muted-foreground/50"}`}
          />
          {fonte.ativa ? "Ativa" : "Pausada"}
        </p>
        <p className="text-sm text-muted-foreground tabular-nums">
          {fonte.ultimaChegadaEm === undefined ? "—" : dataEHora(fonte.ultimaChegadaEm)}
        </p>
        <div className="md:justify-self-end">
          <Button
            variante="contorno"
            aria-expanded={aberta}
            aria-label={`${aberta ? "Fechar" : "Abrir"} ${fonte.nome}`}
            onClick={aoAlternar}
          >
            {aberta ? "Fechar" : "Abrir"}
          </Button>
        </div>
      </div>
      {aberta && <DetalheDaFonte fonte={fonte} admin={admin} />}
    </li>
  );
}

function Lista({ fontes, admin }: { fontes: FonteDeLead[]; admin: boolean }) {
  const [aberta, setAberta] = useState<string>();
  return (
    <ul className="divide-y border-y">
      {fontes.map((f) => (
        <Linha
          key={f.id}
          fonte={f}
          admin={admin}
          aberta={aberta === f.id}
          aoAlternar={() => setAberta(aberta === f.id ? undefined : f.id)}
        />
      ))}
    </ul>
  );
}
