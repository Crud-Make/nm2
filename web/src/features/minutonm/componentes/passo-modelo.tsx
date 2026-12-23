import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useModelos } from "../api/arquivos";
import type { Minuta, Modo } from "../api/minutas";
import { mensagemDoPedido } from "../formatacao";
import { CaixaDaInstrucao } from "./caixa-da-instrucao";
import {
  comAderencia,
  comModelo,
  comModo,
  type CamposDoPedido,
} from "./campos-do-pedido";
import { EscolhaDaAderencia } from "./escolha-da-aderencia";
import { EscolhaDoPerfil } from "./escolha-do-perfil";
import { EscolhaDoModo, VeioDe } from "./modo-da-minuta";
import { EscolhaDaGeracao } from "./opcoes-da-geracao";
import type { ContextoDaCaixa } from "./usar-na-caixa";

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
  // o que o "@" da caixa pôs no contexto
  contexto: ContextoDaCaixa;
  aoMudar: (campos: CamposDoPedido) => void;
  pedindo: boolean;
  erro: unknown;
  aoVoltar: () => void;
  aoGerar: () => void;
}

export function PassoModelo({
  origem,
  campos,
  comLegislacao,
  aoMudar,
  ...props
}: Props) {
  const { contexto, pedindo, erro, aoVoltar, aoGerar } = props;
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
      <CampoDoTitulo
        valor={campos.titulo}
        aoMudar={(titulo) => aoMudar({ ...campos, titulo })}
      />
      <CaixaDaInstrucao
        campos={campos}
        trocaModo={origem === undefined}
        contexto={contexto}
        aoMudar={aoMudar}
      />
      <OpcoesDoPedido
        campos={campos}
        comLegislacao={comLegislacao}
        aoMudar={aoMudar}
      />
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
function ModoOuOrigem({
  origem,
  campos,
  aoMudar,
}: Pick<Props, "origem" | "campos" | "aoMudar">) {
  if (origem !== undefined) return <VeioDe origemId={origem.id} />;
  return (
    <EscolhaDoModo
      valor={campos.modo}
      aoMudar={(modo) => aoMudar(comModo(campos, modo))}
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
          aoMudar(comModelo(campos, doModelo(modeloId), modeloId))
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
        className="h-8 w-full rounded-md border border-input bg-card px-2.5 text-sm"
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

export function CampoDoTitulo({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (v: string) => void;
}) {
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
