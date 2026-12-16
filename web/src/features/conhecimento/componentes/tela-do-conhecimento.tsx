import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMateriais, type Material } from "../api/conhecimento";
import { COLUNAS, LinhaDoMaterial } from "./linha-do-material";
import { NovoMaterial } from "./novo-material";
import { TestarBusca } from "./testar-busca";

interface Props {
  admin: boolean;
  // o chat de ensinar e o manual vêm pela rota: uma feature não importa outra
  ensinar?: ReactNode;
  identidade?: ReactNode;
}

export function TelaDoConhecimento({ admin, ensinar, identidade }: Props) {
  const consulta = useMateriais();
  const [criando, setCriando] = useState(false);
  return (
    <main className="max-w-5xl space-y-6 p-4 md:px-10 md:py-8">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <div className="space-y-1">
          <h1 className="flex items-center gap-2 text-lg font-semibold">
            <img
              src="/caco.webp"
              alt="Caco"
              className="h-8 w-auto rounded-md bg-white px-2 py-1"
            />
          </h1>
          <p className="text-sm text-muted-foreground">
            Documentos que o Caco consulta antes de responder dúvida de fato.
            {!admin && " Só um admin inclui ou muda material."}
          </p>
        </div>
      </div>
      {ensinar && <Secao titulo="Ensinar">{ensinar}</Secao>}
      {identidade && (
        <details className="rounded-lg border">
          <summary className="cursor-pointer px-4 py-3 text-sm font-semibold">
            Identidade do escritório
          </summary>
          <div className="border-t p-4">{identidade}</div>
        </details>
      )}
      <Secao titulo="Materiais">
        <div className="space-y-6">
          {admin && !criando && (
            <Button onClick={() => setCriando(true)}>Novo material</Button>
          )}
          {criando && <NovoMaterial aoFechar={() => setCriando(false)} />}
          {consulta.isPending ? (
            <Carregando rotulo="Lendo os materiais">
              <Esqueleto className="h-40 w-full" />
            </Carregando>
          ) : consulta.isError ? (
            <EstadoErro
              mensagem="Não foi possível ler os materiais do escritório."
              aoTentar={() => void consulta.refetch()}
            />
          ) : consulta.data.length === 0 ? (
            <EstadoVazio titulo="Nenhum material ainda">
              {admin
                ? "Cole as perguntas do escritório ou envie um documento para o Caco parar de passar dúvida simples."
                : "Peça a um admin para incluir o primeiro."}
            </EstadoVazio>
          ) : (
            <Lista materiais={consulta.data} admin={admin} />
          )}
          <TestarBusca />
        </div>
      </Secao>
    </main>
  );
}

function Secao({ titulo, children }: { titulo: string; children: ReactNode }) {
  return (
    <section className="space-y-3">
      <h2 className="text-sm font-semibold">{titulo}</h2>
      {children}
    </section>
  );
}

function Lista({
  materiais,
  admin,
}: {
  materiais: Material[];
  admin: boolean;
}) {
  const [aberta, setAberta] = useState(false);
  return (
    <div className="space-y-3">
      <Button
        variante="contorno"
        aria-expanded={aberta}
        onClick={() => setAberta((a) => !a)}
      >
        {aberta ? "Esconder materiais" : `Ver materiais (${materiais.length})`}
      </Button>
      {aberta && (
        <div className="border-y">
          <div
            aria-hidden
            className={`${COLUNAS} hidden border-b py-2 text-xs font-medium text-muted-foreground md:grid`}
          >
            <span>Nome</span>
            <span>Tipo</span>
            <span>Estado</span>
            <span className="text-right">Trechos</span>
            <span>No ar desde</span>
            <span />
          </div>
          <ul className="divide-y">
            {materiais.map((m) => (
              <LinhaDoMaterial key={m.id} material={m} admin={admin} />
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}
