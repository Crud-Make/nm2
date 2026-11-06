import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import {
  ErroDoCampo,
  useCamposDaLista,
  useCriarSubtarefa,
  type CampoEmVigor,
} from "../../api/campos-valores";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { Linha } from "../painel/linha-do-campo";
import { EditorDoCampo, ehCalculado } from "./editor-do-campo";

interface Props {
  paiId: string;
  listaId: string;
}

type Valores = Record<string, unknown>;

const preenchidos = (campos: readonly CampoEmVigor[], valores: Valores) =>
  campos.flatMap((c) => {
    const valor = valores[c.id];
    return valor === undefined || valor === null ? [] : [{ campoId: c.id, valor }];
  });

// a subtarefa nasce na lista da pai: os campos obrigatórios dela são pedidos aqui (spec 055, item 26)
export function NovaSubtarefa({ paiId, listaId }: Props) {
  const [nome, setNome] = useState("");
  const [valores, setValores] = useState<Valores>({});
  const [rodada, setRodada] = useState(0);
  const campos = useCamposDaLista(listaId);
  const obrigatorios = (campos.data ?? []).filter((c) => c.obrigatorio && !ehCalculado(c));
  const criar = useCriarSubtarefa(paiId);
  const limpar = () => {
    setNome("");
    setValores({});
    setRodada((r) => r + 1);
  };
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const descricao = nome.trim();
    if (descricao === "") return;
    criar.mutate({ descricao, campos: preenchidos(obrigatorios, valores) }, { onSuccess: limpar });
  };
  return (
    <form onSubmit={enviar} className="flex flex-col gap-2">
      <NomeDaSubtarefa nome={nome} aoMudar={setNome} criando={criar.isPending} />
      {campos.isError && (
        <ErroPerto texto="Não foi possível carregar os campos obrigatórios desta lista." />
      )}
      <CamposObrigatorios
        key={rodada}
        campos={obrigatorios}
        listaId={listaId}
        valores={valores}
        erro={criar.error}
        aoMudar={(campoId, valor) => setValores((v) => ({ ...v, [campoId]: valor }))}
      />
    </form>
  );
}

function NomeDaSubtarefa(p: { nome: string; aoMudar: (nome: string) => void; criando: boolean }) {
  return (
    <div className="flex gap-2">
      <input
        aria-label="Nome da subtarefa"
        value={p.nome}
        maxLength={500}
        placeholder="Nome da subtarefa"
        onChange={(e) => p.aoMudar(e.target.value)}
        className="h-8 min-w-0 flex-1 rounded-md border border-input bg-card px-2 text-[13px]"
      />
      <Button type="submit" variante="contorno" className="h-8" disabled={p.criando}>
        Criar subtarefa
      </Button>
    </div>
  );
}

interface CamposProps {
  campos: readonly CampoEmVigor[];
  listaId: string;
  valores: Valores;
  erro: Error | null;
  aoMudar: (campoId: string, valor: unknown) => void;
}

// o 422 aponta o campo (campoId) ou os que faltam (faltam); o resto vai embaixo do formulário
function CamposObrigatorios({ campos, listaId, valores, erro, aoMudar }: CamposProps) {
  const doCampo = (id: string) => textoDoCampo(id, erro);
  const noCampo = campos.some((c) => doCampo(c.id) !== undefined);
  return (
    <>
      {campos.map((c) => (
        <Linha key={c.id} rotulo={`${c.nome} *`}>
          <EditorDoCampo
            campo={c}
            valor={valores[c.id] ?? null}
            contexto={{ listaId, anexos: [] }}
            aoGravar={(valor) => aoMudar(c.id, valor)}
          />
          <ErroPerto texto={doCampo(c.id)} />
        </Linha>
      ))}
      <ErroPerto texto={noCampo ? undefined : mensagemDoErro(erro)} />
    </>
  );
}

function textoDoCampo(campoId: string, erro: Error | null) {
  if (!(erro instanceof ErroDoCampo)) return undefined;
  if (erro.faltam.includes(campoId)) return "Preencha este campo para criar a subtarefa.";
  if (erro.campoId === campoId) return erro.titulo ?? "Valor que não serve para este campo.";
  return undefined;
}
