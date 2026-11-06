import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useModelos } from "../api/arquivos";
import type { Aderencia, Minuta, Modo } from "../api/minutas";
import { mensagemDoPedido } from "../formatacao";
import { aderenciaDoModelo, EscolhaDaAderencia } from "./escolha-da-aderencia";
import { EscolhaDoPerfil } from "./escolha-do-perfil";
import { EscolhaDoModo, VeioDe } from "./modo-da-minuta";
import { EscolhaDaGeracao, opcoesDoModo, type OpcoesDaGeracao } from "./opcoes-da-geracao";

export interface CamposDoPedido {
  titulo: string;
  instrucao: string;
  modeloId: string;
  modo: Modo;
  // "" = sem perfil; no chat não vale
  perfilId: string;
  // só vale na minuta com modelo; fora disso o pedido não manda (o back usa Rigoroso)
  aderencia: Aderencia;
  opcoes: OpcoesDaGeracao;
}

const ENVIAR: Record<Modo, string> = {
  minuta: "Gerar minuta",
  chat: "Abrir conversa",
  analise: "Gerar análise",
};

// no Chat a instrução é a primeira mensagem: sem ela, não abre
function podePedir({ titulo, instrucao, modo }: CamposDoPedido): boolean {
  return titulo.trim() !== "" && (modo !== "chat" || instrucao.trim() !== "");
}

interface Props {
  origem: Minuta | undefined;
  campos: CamposDoPedido;
  // há artigos de legislação no contexto (o Molde não os usa)
  comLegislacao: boolean;
  aoMudar: (campos: CamposDoPedido) => void;
  pedindo: boolean;
  erro: unknown;
  aoVoltar: () => void;
  aoGerar: () => void;
}

export function PassoModelo({ origem, campos, comLegislacao, aoMudar, ...props }: Props) {
  const { pedindo, erro, aoVoltar, aoGerar } = props;
  const pode = podePedir(campos) && !pedindo;
  return (
    <form
      className="space-y-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (pode) aoGerar();
      }}
    >
      <ModoOuOrigem origem={origem} campos={campos} aoMudar={aoMudar} />
      <ModeloEPerfil campos={campos} aoMudar={aoMudar} />
      <CampoDoTitulo valor={campos.titulo} aoMudar={(titulo) => aoMudar({ ...campos, titulo })} />
      <CampoDeInstrucao
        valor={campos.instrucao}
        aoMudar={(instrucao) => aoMudar({ ...campos, instrucao })}
      />
      <OpcoesDoPedido campos={campos} comLegislacao={comLegislacao} aoMudar={aoMudar} />
      {erro !== null && <ErroDoPedido erro={erro} />}
      <div className="flex gap-2">
        <Button variante="contorno" onClick={aoVoltar}>
          Voltar ao contexto
        </Button>
        <Button type="submit" disabled={!pode}>
          {pedindo ? "Pedindo…" : ENVIAR[campos.modo]}
        </Button>
      </div>
    </form>
  );
}

// a Planejada só na minuta e a pesquisa web na minuta e na análise; nenhuma das duas no Molde
function OpcoesDoPedido({
  campos,
  comLegislacao,
  aoMudar,
}: Pick<Props, "campos" | "comLegislacao" | "aoMudar">) {
  const molde = campos.aderencia === "molde";
  return (
    <>
      <EscolhaDaGeracao
        modo={campos.modo}
        planejavel={campos.modo === "minuta" && !molde}
        pesquisavel={campos.modo !== "chat" && !molde}
        valor={campos.opcoes}
        aoMudar={(opcoes) => aoMudar({ ...campos, opcoes })}
      />
      {molde && comLegislacao && (
        <p className="text-sm text-muted-foreground">
          O Molde só troca os dados do caso: a legislação escolhida não entra.
        </p>
      )}
    </>
  );
}

function ErroDoPedido({ erro }: { erro: unknown }) {
  return (
    <p role="alert" className="text-sm text-destructive">
      {mensagemDoPedido(erro)}
    </p>
  );
}

// com origem, o pedido é sempre Minuta (origemId só vale no modo minuta)
function ModoOuOrigem({ origem, campos, aoMudar }: Pick<Props, "origem" | "campos" | "aoMudar">) {
  if (origem !== undefined) return <VeioDe origemId={origem.id} />;
  return (
    <EscolhaDoModo
      valor={campos.modo}
      aoMudar={(modo) =>
        aoMudar({
          ...campos,
          modo,
          opcoes: opcoesDoModo(modo),
          perfilId: modo === "chat" ? "" : campos.perfilId,
          aderencia: "rigoroso",
        })
      }
    />
  );
}

// a aderência só aparece na minuta com modelo; o perfil vale para minuta e análise (no chat não aparece)
function ModeloEPerfil({ campos, aoMudar }: Pick<Props, "campos" | "aoMudar">) {
  const modelos = useModelos();
  const doModelo = (id: string) => modelos.data?.find((m) => m.id === id);
  const modelo = doModelo(campos.modeloId);
  return (
    <>
      <EscolhaDoModelo
        valor={campos.modeloId}
        aoMudar={(modeloId) =>
          aoMudar({
            ...campos,
            modeloId,
            aderencia: aderenciaDoModelo(doModelo(modeloId), campos.aderencia),
          })
        }
      />
      {campos.modo === "minuta" && modelo !== undefined && (
        <EscolhaDaAderencia
          modelo={modelo}
          valor={campos.aderencia}
          aoMudar={(aderencia) => aoMudar(comAderencia(campos, aderencia))}
        />
      )}
      {campos.modo !== "chat" && (
        <EscolhaDoPerfil
          valor={campos.perfilId}
          aoMudar={(perfilId) => aoMudar({ ...campos, perfilId })}
        />
      )}
    </>
  );
}

// o Molde é sempre Instantânea e sem pesquisa web (spec 056-B2 e C3)
function comAderencia(campos: CamposDoPedido, aderencia: Aderencia): CamposDoPedido {
  if (aderencia !== "molde") return { ...campos, aderencia };
  const opcoes = { ...campos.opcoes, planejamento: "instantanea" as const, pesquisaWeb: false };
  return { ...campos, aderencia, opcoes };
}

export function EscolhaDoModelo({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (id: string) => void;
}) {
  const modelos = useModelos();
  return (
    <div className="space-y-1">
      <Label htmlFor="modelo-da-minuta">Modelo de peça (opcional)</Label>
      <select
        id="modelo-da-minuta"
        className="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm"
        value={valor}
        disabled={!modelos.isSuccess}
        onChange={(e) => aoMudar(e.target.value)}
      >
        <option value="">
          {modelos.isPending
            ? "Lendo os modelos…"
            : modelos.isError
              ? "Não foi possível ler os modelos"
              : "Sem modelo (estrutura neutra)"}
        </option>
        {modelos.data?.map((m) => (
          <option key={m.id} value={m.id}>
            {m.nome}
          </option>
        ))}
      </select>
    </div>
  );
}

export function CampoDeInstrucao({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (v: string) => void;
}) {
  return (
    <div className="space-y-1">
      <Label htmlFor="instrucao-da-minuta">Instrução</Label>
      <textarea
        id="instrucao-da-minuta"
        maxLength={4000}
        rows={4}
        placeholder="O que a peça pede e o que destacar do caso"
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}

export function CampoDoTitulo({ valor, aoMudar }: { valor: string; aoMudar: (v: string) => void }) {
  return (
    <div className="space-y-1">
      <Label htmlFor="titulo-da-minuta">Título</Label>
      <Input
        id="titulo-da-minuta"
        maxLength={160}
        placeholder="Petição inicial"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}
