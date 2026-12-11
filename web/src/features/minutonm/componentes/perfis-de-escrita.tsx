import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { usePerfis, type PerfilEscrita } from "../api/perfis";
import { CriarComIA } from "./criar-com-ia";
import { FormularioDoPerfil } from "./formulario-do-perfil";
import { LinhaDoPerfil } from "./linha-do-perfil";
import {
  RASCUNHO_VAZIO,
  rascunhoDoPerfil,
  rascunhoDosCampos,
  type Rascunho,
} from "./rascunho-do-perfil";

type Tela =
  | { tipo: "lista" }
  | { tipo: "ia" }
  | { tipo: "formulario"; id?: string; inicial: Rascunho };

const LISTA: Tela = { tipo: "lista" };

function tituloDa(tela: Tela): string {
  if (tela.tipo === "lista") return "Perfis de escrita";
  if (tela.tipo === "ia") return "Criar com IA";
  return tela.id === undefined ? "Novo perfil" : "Editar perfil";
}

// aba Perfis de escrita do MinutoNM: cada perfil diz como o advogado escreve um tipo de peça
export function PerfisDeEscrita() {
  const [tela, setTela] = useState<Tela>(LISTA);
  const criar = () => setTela({ tipo: "formulario", inicial: RASCUNHO_VAZIO });
  const comIA = () => setTela({ tipo: "ia" });
  return (
    <section aria-labelledby="titulo-perfis" className="space-y-3">
      <h2 id="titulo-perfis" className="text-base font-semibold">
        {tituloDa(tela)}
      </h2>
      {tela.tipo === "lista" && (
        <Perfis
          aoCriar={criar}
          aoCriarComIA={comIA}
          aoEditar={(p) =>
            setTela({
              tipo: "formulario",
              id: p.id,
              inicial: rascunhoDoPerfil(p),
            })
          }
        />
      )}
      {tela.tipo === "ia" && (
        <CriarComIA
          aoCancelar={() => setTela(LISTA)}
          aoPropor={(campos, pecaIds) =>
            setTela({
              tipo: "formulario",
              inicial: rascunhoDosCampos(campos, "", pecaIds),
            })
          }
        />
      )}
      {tela.tipo === "formulario" && (
        <FormularioDoPerfil
          perfilId={tela.id}
          inicial={tela.inicial}
          aoTerminar={() => setTela(LISTA)}
        />
      )}
    </section>
  );
}

interface AcoesProps {
  aoCriar: () => void;
  aoCriarComIA: () => void;
}

function Acoes({ aoCriar, aoCriarComIA }: AcoesProps) {
  return (
    <div className="flex flex-wrap gap-2">
      <Button onClick={aoCriar}>Criar perfil</Button>
      <Button variante="contorno" onClick={aoCriarComIA}>
        Criar com IA
      </Button>
    </div>
  );
}

function Perfis(p: AcoesProps & { aoEditar: (perfil: PerfilEscrita) => void }) {
  const consulta = usePerfis();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo os perfis">
        <Esqueleto className="h-16 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler os seus perfis."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) return <SemPerfis {...p} />;
  return (
    <div className="space-y-3">
      <Acoes aoCriar={p.aoCriar} aoCriarComIA={p.aoCriarComIA} />
      <ul className="divide-y border-y">
        {consulta.data.map((perfil) => (
          <LinhaDoPerfil
            key={perfil.id}
            perfil={perfil}
            aoEditar={() => p.aoEditar(perfil)}
          />
        ))}
      </ul>
    </div>
  );
}

function SemPerfis(p: AcoesProps) {
  return (
    <div className="space-y-3">
      <EstadoVazio titulo="Nenhum perfil ainda">
        Um perfil guarda o tom, a formalidade e as peças de exemplo de um tipo
        de peça. Na hora de pedir a minuta, escolha o perfil.
      </EstadoVazio>
      <div className="flex justify-center">
        <Acoes aoCriar={p.aoCriar} aoCriarComIA={p.aoCriarComIA} />
      </div>
    </div>
  );
}
