import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useCriarEspaco, useCriarLista, useCriarPasta, useEditarNo } from "../api/arvore";
import type { Espaco } from "../api/tipos";
import type { Acao } from "./acoes";
import { ErroPerto, mensagemDoErro } from "./erro-perto";
import { MembrosDoEspaco } from "./membros-do-espaco";
import { TemplateDoNo, tipoCriado } from "./template-do-no";

type AcaoDeFormulario = Exclude<
  Acao,
  {
    tipo:
      | "status"
      | "funcoes"
      | "lixeira"
      | "tags"
      | "tipos"
      | "campos"
      | "campos-da-lista"
      | "formularios"
      | "ativar-sprints"
      | "sprints";
  }
>;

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

function useGravar(acao: AcaoDeFormulario) {
  const criarEspaco = useCriarEspaco();
  const criarPasta = useCriarPasta();
  const criarLista = useCriarLista();
  const editar = useEditarNo();
  const pendente = [criarEspaco, criarPasta, criarLista, editar].some((m) => m.isPending);
  const gravar = (dados: Dados, fim: { onSuccess: () => void; onError: (e: Error) => void }) => {
    const base = { nome: dados.nome, cor: dados.cor };
    const espaco = {
      ...base,
      privado: dados.privado,
      membros: dados.privado ? dados.membros : [],
    };
    const modelo = { modeloEstruturaId: dados.modeloEstruturaId };
    if (acao.tipo === "novo-espaco") return criarEspaco.mutate({ ...espaco, ...modelo }, fim);
    if (acao.tipo === "nova-pasta")
      return criarPasta.mutate({ ...base, ...modelo, espacoId: acao.espacoId }, fim);
    if (acao.tipo === "nova-lista") {
      const onde = { espacoId: acao.espacoId, pastaId: acao.pastaId };
      return criarLista.mutate({ ...base, ...modelo, ...onde }, fim);
    }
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
  // "Começar de um template" (055-A2); ausente = em branco
  modeloEstruturaId?: string;
}

function dadosIniciais(espaco: Espaco | undefined, nome: string, cor: string): Dados {
  return {
    nome,
    cor,
    privado: espaco?.privado ?? false,
    membros: espaco?.membros ?? [],
  };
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
    gravar({ ...dados, nome }, { onSuccess: aoFechar, onError: (e) => setErro(mensagemDoErro(e)) });
  };
  const mudar = (parte: Partial<Dados>) => setDados((antes) => ({ ...antes, ...parte }));
  return (
    <form noValidate onSubmit={enviar} className="flex max-w-md flex-col gap-4">
      {acao.tipo !== "editar" && (
        <TemplateDoNo
          tipo={tipoCriado(acao.tipo)}
          valor={dados.modeloEstruturaId}
          aoMudar={(modeloEstruturaId) => mudar({ modeloEstruturaId })}
        />
      )}
      <NomeECor dados={dados} invalido={erro !== undefined} aoMudar={mudar} />
      {ehEspaco(acao) && (
        <MembrosDoEspaco privado={dados.privado} membros={dados.membros} aoMudar={mudar} />
      )}
      <ErroPerto texto={erro} />
      <Botoes rotulo={TITULO[acao.tipo]} pendente={pendente} aoCancelar={aoFechar} />
    </form>
  );
}

function Botoes(p: { rotulo: string; pendente: boolean; aoCancelar: () => void }) {
  return (
    <div className="flex gap-2">
      <Button type="submit" disabled={p.pendente}>
        {p.rotulo}
      </Button>
      <Button variante="contorno" onClick={p.aoCancelar}>
        Cancelar
      </Button>
    </div>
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
