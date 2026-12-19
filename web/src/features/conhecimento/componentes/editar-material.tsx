import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import {
  useEditarMaterial,
  type Edicao,
  type Material,
} from "../api/conhecimento";
import { mensagemDoErro, podeEditarTexto } from "../formatacao";
import { CampoNome, CampoSoDirecao, CampoTexto } from "./campos";

interface Props {
  material: Material;
  aoFechar: () => void;
}

// a API não devolve o texto: o campo fica vazio e só troca o texto quando algo é colado
function useEdicao({ material, aoFechar }: Props) {
  const [nome, setNome] = useState(material.nome);
  const [texto, setTexto] = useState("");
  const [soDirecao, setSoDirecao] = useState(material.restritaDirecao);
  const editar = useEditarMaterial(material.id);
  const nomeNovo = nome.trim();
  const mudanca: Edicao = {
    ...(nomeNovo !== material.nome && nomeNovo !== ""
      ? { nome: nomeNovo }
      : {}),
    ...(texto.trim() !== "" ? { texto } : {}),
    ...(soDirecao !== material.restritaDirecao
      ? { restritaDirecao: soDirecao }
      : {}),
  };
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    editar.mutate(mudanca, { onSuccess: aoFechar });
  }
  return {
    nome,
    setNome,
    texto,
    setTexto,
    soDirecao,
    setSoDirecao,
    editar,
    temMudanca: Object.keys(mudanca).length > 0,
    salvar,
  };
}

export function EditarMaterial(props: Props) {
  const { material, aoFechar } = props;
  const e = useEdicao(props);
  return (
    <form
      onSubmit={e.salvar}
      aria-label={`Editar ${material.nome}`}
      className="mt-3 max-w-2xl space-y-3 border-l-2 border-border pl-3"
    >
      <CampoNome
        id={`nome-${material.id}`}
        valor={e.nome}
        aoMudar={e.setNome}
      />
      {podeEditarTexto(material) && (
        <CampoTexto
          id={`texto-${material.id}`}
          rotulo="Texto novo (vazio mantém o atual)"
          valor={e.texto}
          faq={material.tipo === "faq"}
          aoMudar={e.setTexto}
        />
      )}
      <CampoSoDirecao
        id={`so-direcao-${material.id}`}
        valor={e.soDirecao}
        aoMudar={e.setSoDirecao}
      />
      {e.editar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(
            e.editar.error,
            "Não foi possível salvar. Tente de novo.",
          )}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={!e.temMudanca || e.editar.isPending}>
          {e.editar.isPending ? "Salvando…" : "Salvar mudanças"}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}
