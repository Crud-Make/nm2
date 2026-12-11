import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useEstilo } from "../api/estilo";
import { useSalvarPerfil } from "../api/perfis";
import { detalheDoErro } from "../api/problema";
import { Grupo } from "./opcoes-da-geracao";
import { PecasDoPerfil } from "./pecas-do-perfil";
import {
  entradaDoRascunho,
  EXTENSOES,
  FORMALIDADES,
  problemaDoRascunho,
  type Rascunho,
} from "./rascunho-do-perfil";

const AREA =
  "w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

const FRASES_DA_FORMALIDADE: Record<Rascunho["formalidade"], string> = {
  formal: "Linguagem forense tradicional",
  equilibrada: "Técnica, sem rebuscamento",
  simples: "Direta, fácil de ler",
};

const FRASES_DA_EXTENSAO: Record<Rascunho["extensao"], string> = {
  concisa: "Só o essencial de cada tese",
  media: "Desenvolve as teses principais",
  detalhada: "Fundamenta ponto a ponto",
};

const opcoes = <T extends string>(
  rotulos: Record<T, string>,
  frases: Record<T, string>,
) =>
  (Object.keys(rotulos) as T[]).map((valor) => ({
    valor,
    rotulo: rotulos[valor],
    frase: frases[valor],
  }));

function mensagemDoErro(erro: unknown): string {
  if (ehStatus(erro, 409))
    return "Já existe um perfil seu com esse nome. Escolha outro.";
  if (ehStatus(erro, 404)) return "Este perfil foi apagado. Volte à lista.";
  if (ehStatus(erro, 422)) {
    return (
      detalheDoErro(erro) ??
      "Alguma peça escolhida não é sua ou não existe mais."
    );
  }
  return "Não foi possível salvar o perfil. Tente de novo.";
}

interface Props {
  perfilId?: string;
  inicial: Rascunho;
  aoTerminar: () => void;
}

// peça tirada de Meu estilo depois de escolhida não vai no PUT (seria 422)
function usePecasVivas(ids: string[]): string[] {
  const estilo = useEstilo();
  if (!estilo.isSuccess) return ids;
  return ids.filter((id) => estilo.data.pecas.some((p) => p.id === id));
}

type Mudar = (parcial: Partial<Rascunho>) => void;

// criar ou editar: nome, como escreve e as peças de exemplo (spec 056, item 11)
export function FormularioDoPerfil({ perfilId, inicial, aoTerminar }: Props) {
  const salvar = useSalvarPerfil();
  const [r, setR] = useState(inicial);
  const vivas = usePecasVivas(r.pecaIds);
  const [chave] = useState(() => crypto.randomUUID());
  const problema = problemaDoRascunho(r);
  const mudar: Mudar = (parcial) => setR({ ...r, ...parcial });
  return (
    <form
      aria-label={perfilId === undefined ? "Novo perfil" : "Editar perfil"}
      className="max-w-2xl space-y-4"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (problema !== undefined) return;
        const pedido = {
          id: perfilId,
          entrada: entradaDoRascunho({ ...r, pecaIds: vivas }),
          chave,
        };
        salvar.mutate(pedido, { onSuccess: aoTerminar });
      }}
    >
      <CampoDeTexto
        id="perfil-nome"
        rotulo="Nome do perfil"
        maximo={80}
        valor={r.nome}
        aoMudar={(nome) => mudar({ nome })}
      />
      <ComoEscreve r={r} mudar={mudar} />
      <PecasDoPerfil
        legenda="Peças de exemplo (até 10, de Meu estilo)"
        marcados={vivas}
        aoMudar={(pecaIds) => mudar({ pecaIds })}
      />
      <Rodape problema={problema} salvar={salvar} aoCancelar={aoTerminar} />
    </form>
  );
}

interface RodapeProps {
  problema: string | undefined;
  salvar: ReturnType<typeof useSalvarPerfil>;
  aoCancelar: () => void;
}

// o que falta para salvar fica neutro; o erro do servidor, em vermelho perto do botão
function Rodape({ problema, salvar, aoCancelar }: RodapeProps) {
  return (
    <>
      {problema !== undefined && (
        <p className="text-sm text-muted-foreground">{problema}</p>
      )}
      {salvar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(salvar.error)}
        </p>
      )}
      <div className="flex gap-2">
        <Button
          type="submit"
          disabled={problema !== undefined || salvar.isPending}
        >
          {salvar.isPending ? "Salvando…" : "Salvar perfil"}
        </Button>
        <Button variante="fantasma" onClick={aoCancelar}>
          Cancelar
        </Button>
      </div>
    </>
  );
}

function ComoEscreve({ r, mudar }: { r: Rascunho; mudar: Mudar }) {
  return (
    <>
      <CampoDeArea
        id="perfil-tom"
        rotulo="Tom"
        maximo={300}
        linhas={2}
        valor={r.tom}
        dica="Ex.: firme e técnico, sem adjetivos"
        aoMudar={(tom) => mudar({ tom })}
      />
      <Grupo
        nome="formalidade"
        legenda="Formalidade"
        atual={r.formalidade}
        opcoes={opcoes(FORMALIDADES, FRASES_DA_FORMALIDADE)}
        aoMudar={(formalidade) => mudar({ formalidade })}
      />
      <Grupo
        nome="extensao"
        legenda="Extensão"
        atual={r.extensao}
        opcoes={opcoes(EXTENSOES, FRASES_DA_EXTENSAO)}
        aoMudar={(extensao) => mudar({ extensao })}
      />
      <CampoDeArea
        id="perfil-estrutura"
        rotulo="Estrutura (opcional)"
        maximo={2000}
        linhas={4}
        valor={r.estrutura}
        dica="Tópicos e ordem que a peça segue"
        aoMudar={(estrutura) => mudar({ estrutura })}
      />
      <Expressoes r={r} mudar={mudar} />
    </>
  );
}

function Expressoes({ r, mudar }: { r: Rascunho; mudar: Mudar }) {
  return (
    <>
      <CampoDeArea
        id="perfil-usar"
        rotulo="Expressões a usar (uma por linha)"
        linhas={3}
        valor={r.usar}
        aoMudar={(usar) => mudar({ usar })}
      />
      <CampoDeArea
        id="perfil-evitar"
        rotulo="Expressões a evitar (uma por linha)"
        linhas={3}
        valor={r.evitar}
        aoMudar={(evitar) => mudar({ evitar })}
      />
    </>
  );
}

interface Campo {
  id: string;
  rotulo: string;
  valor: string;
  maximo?: number;
  aoMudar: (valor: string) => void;
}

function CampoDeTexto({ id, rotulo, valor, maximo, aoMudar }: Campo) {
  return (
    <div className="space-y-1">
      <Label htmlFor={id}>{rotulo}</Label>
      <Input
        id={id}
        maxLength={maximo}
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}

function CampoDeArea(p: Campo & { linhas: number; dica?: string }) {
  return (
    <div className="space-y-1">
      <Label htmlFor={p.id}>{p.rotulo}</Label>
      <textarea
        id={p.id}
        rows={p.linhas}
        maxLength={p.maximo}
        placeholder={p.dica}
        className={AREA}
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value)}
      />
    </div>
  );
}
