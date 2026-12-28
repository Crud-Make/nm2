import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha } from "@/ui/estado";

import { useCriarInforme, useInformes, type Informe } from "../api/informes";
import { EditorDeInforme } from "./quadro-de-informes/editor";
import { Nota } from "./quadro-de-informes/nota";
import { erroDoEnvio } from "./quadro-de-informes/prioridade";
import "./informe-da-equipe.css";

function ativos(total: number): string {
  return total === 1 ? "1 ativo" : `${total} ativos`;
}

function Cabecalho(p: { total: number | null; acao?: ReactNode }) {
  return (
    <header className="quadro-cabecalho">
      <div className="flex min-w-0 items-baseline gap-2">
        <h2 id="quadro-informes-titulo" className="quadro-titulo">
          <span className="quadro-marca">Quadro de informes</span>
        </h2>
        <p className="hidden truncate text-xs text-muted-foreground sm:block">
          Recados do escritório para toda a equipe
        </p>
      </div>
      <div className="flex shrink-0 items-center gap-2">
        {p.total === null ? null : (
          <span className="quadro-contador tabular-nums">{ativos(p.total)}</span>
        )}
        {p.acao}
      </div>
    </header>
  );
}

function Quadro({
  total,
  acao,
  children,
}: {
  total: number | null;
  acao?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section aria-labelledby="quadro-informes-titulo" className="quadro-informes">
      <Cabecalho total={total} acao={acao} />
      {children}
    </section>
  );
}

function NovoInforme({ aoFechar }: { aoFechar: () => void }) {
  const criar = useCriarInforme();
  return (
    <div className="quadro-nota quadro-nota-nova">
      <EditorDeInforme
        id="informe-novo"
        inicial={{ texto: "", prioridade: "normal" }}
        rotulo="Publicar informe"
        rotuloEnviando="Publicando"
        enviando={criar.isPending}
        erro={criar.isError ? erroDoEnvio(criar.error) : null}
        aoEnviar={(r) => criar.mutate(r, { onSuccess: aoFechar })}
        aoCancelar={aoFechar}
      />
    </div>
  );
}

// a ordem é a do servidor (prioridade, depois o mais recente): não reordenar aqui (spec 095)
function Notas({ informes, admin }: { informes: Informe[]; admin: boolean }) {
  if (informes.length === 0) {
    return <p className="quadro-vazio">Nenhum informe para a equipe agora.</p>;
  }
  return (
    <ul className="quadro-grade">
      {informes.map((i) => (
        <Nota key={i.id} informe={i} admin={admin} />
      ))}
    </ul>
  );
}

function Carregando() {
  return (
    <Quadro total={null}>
      <p role="status" className="sr-only">
        Carregando os informes da equipe
      </p>
      <ul aria-hidden className="quadro-grade">
        {[0, 1, 2, 3].map((n) => (
          <li key={n} className="quadro-nota quadro-esqueleto" />
        ))}
      </ul>
    </Quadro>
  );
}

function Erro({ tentar }: { tentar: () => void }) {
  return (
    <Quadro total={null}>
      <div role="alert" className="quadro-vazio flex flex-wrap items-center justify-center gap-3">
        Não foi possível carregar os informes. Confira a conexão e tente de novo.
        <Button variante="contorno" className="h-7 px-2.5 text-xs" onClick={tentar}>
          Tentar de novo
        </Button>
      </div>
    </Quadro>
  );
}

function QuadroDoAdmin({ informes }: { informes: Informe[] }) {
  const [escrevendo, setEscrevendo] = useState(false);
  const acao = escrevendo ? null : (
    <Button className="h-7 px-2.5 text-xs" onClick={() => setEscrevendo(true)}>
      Novo informe
    </Button>
  );
  return (
    <Quadro total={informes.length} acao={acao}>
      {escrevendo ? <NovoInforme aoFechar={() => setEscrevendo(false)} /> : null}
      <Notas informes={informes} admin />
    </Quadro>
  );
}

// Quadro de informes do Meu Painel (spec 095, item 2): o admin escreve, altera e encerra; a equipe só lê.
export function InformeDaEquipe({ admin }: { admin: boolean }) {
  const informes = useInformes();
  if (informes.isPending) return <Carregando />;
  if (informes.isLoadingError) return <Erro tentar={() => void informes.refetch()} />;
  if (admin) {
    return (
      <>
        <AvisoDeFalha consulta={informes} />
        <QuadroDoAdmin informes={informes.data} />
      </>
    );
  }
  return (
    <Quadro total={informes.data.length}>
      <Notas informes={informes.data} admin={false} />
    </Quadro>
  );
}
