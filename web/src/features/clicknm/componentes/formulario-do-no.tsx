import { useState, type FormEvent } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useCriarEspaco, useCriarLista, useCriarPasta, useEditarNo } from "../api/arvore";
import type { Espaco } from "../api/tipos";
import type { Acao } from "./acoes";
import { ErroPerto } from "./erro-perto";
import { MembrosDoEspaco } from "./membros-do-espaco";

type AcaoDeFormulario = Exclude<Acao, { tipo: "status" }>;

const COR_PADRAO = "#6b7280";

const TITULO: Record<AcaoDeFormulario["tipo"], string> = {
  "novo-espaco": "Criar espaço",
  "nova-pasta": "Criar pasta",
  "nova-lista": "Criar lista",
  editar: "Salvar",
};

function inicial(acao: AcaoDeFormulario) {
  if (acao.tipo !== "editar") return { nome: "", cor: COR_PADRAO, espaco: undefined };
  const { no } = acao;
  if (no.tipo === "espaco") return { nome: no.espaco.nome, cor: no.espaco.cor, espaco: no.espaco };
  if (no.tipo === "pasta") return { nome: no.pasta.nome, cor: no.pasta.cor, espaco: undefined };
  return { nome: no.lista.nome, cor: no.lista.cor, espaco: undefined };
}

function ehEspaco(acao: AcaoDeFormulario) {
  return acao.tipo === "novo-espaco" || (acao.tipo === "editar" && acao.no.tipo === "espaco");
}

function mensagem(erro: Error) {
  if (erro instanceof ErroDaApi && erro.titulo !== undefined) return erro.titulo;
  return "Não foi possível gravar. Confira a conexão e tente de novo.";
}

function useGravar(acao: AcaoDeFormulario) {
  const criarEspaco = useCriarEspaco();
  const criarPasta = useCriarPasta();
  const criarLista = useCriarLista();
  const editar = useEditarNo();
  const pendente = [criarEspaco, criarPasta, criarLista, editar].some((m) => m.isPending);
  const gravar = (dados: Dados, fim: { onSuccess: () => void; onError: (e: Error) => void }) => {
    const base = { nome: dados.nome, cor: dados.cor };
    const espaco = { ...base, privado: dados.privado, membros: dados.privado ? dados.membros : [] };
    if (acao.tipo === "novo-espaco") return criarEspaco.mutate(espaco, fim);
    if (acao.tipo === "nova-pasta")
      return criarPasta.mutate({ ...base, espacoId: acao.espacoId }, fim);
    if (acao.tipo === "nova-lista")
      return criarLista.mutate({ ...base, espacoId: acao.espacoId, pastaId: acao.pastaId }, fim);
    const { no } = acao;
    if (no.tipo === "espaco")
      return editar.mutate({ tipo: "espaco", id: no.espaco.id, corpo: espaco }, fim);
    const id = no.tipo === "pasta" ? no.pasta.id : no.lista.id;
    editar.mutate({ tipo: no.tipo, id, corpo: base }, fim);
  };
  return { gravar, pendente };
}

interface Dados {
  nome: string;
  cor: string;
  privado: boolean;
  membros: string[];
}

function dadosIniciais(espaco: Espaco | undefined, nome: string, cor: string): Dados {
  return { nome, cor, privado: espaco?.privado ?? false, membros: espaco?.membros ?? [] };
}

export function FormularioDoNo({
  acao,
  aoFechar,
}: {
  acao: AcaoDeFormulario;
  aoFechar: () => void;
}) {
  const ini = inicial(acao);
  const [dados, setDados] = useState(() => dadosIniciais(ini.espaco, ini.nome, ini.cor));
  const [erro, setErro] = useState<string>();
  const { gravar, pendente } = useGravar(acao);
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const nome = dados.nome.trim();
    if (nome === "" || nome.length > 100) return setErro("O nome precisa ter de 1 a 100 letras");
    setErro(undefined);
    gravar({ ...dados, nome }, { onSuccess: aoFechar, onError: (e) => setErro(mensagem(e)) });
  };
  const mudar = (parte: Partial<Dados>) => setDados((antes) => ({ ...antes, ...parte }));
  return (
    <form noValidate onSubmit={enviar} className="flex max-w-md flex-col gap-4">
      <NomeECor dados={dados} invalido={erro !== undefined} aoMudar={mudar} />
      {ehEspaco(acao) && (
        <MembrosDoEspaco privado={dados.privado} membros={dados.membros} aoMudar={mudar} />
      )}
      <ErroPerto texto={erro} />
      <div className="flex gap-2">
        <Button type="submit" disabled={pendente}>
          {TITULO[acao.tipo]}
        </Button>
        <Button variante="contorno" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}

interface NomeECorProps {
  dados: Dados;
  invalido: boolean;
  aoMudar: (parte: Partial<Dados>) => void;
}

function NomeECor({ dados, invalido, aoMudar }: NomeECorProps) {
  return (
    <>
      <label className="flex flex-col gap-1 text-sm">
        Nome
        <Input
          value={dados.nome}
          maxLength={100}
          onChange={(e) => aoMudar({ nome: e.target.value })}
          aria-invalid={invalido}
        />
      </label>
      <label className="flex items-center gap-2 text-sm">
        Cor
        <input
          type="color"
          value={dados.cor}
          onChange={(e) => aoMudar({ cor: e.target.value.toLowerCase() })}
          className="h-8 w-12 rounded border"
        />
      </label>
    </>
  );
}
