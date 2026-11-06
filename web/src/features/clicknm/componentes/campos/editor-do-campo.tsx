import type { ComponentType } from "react";

import type { CampoEmVigor, TipoCampo } from "../../api/campos-valores";
import { EditorData } from "./editor-de-data";
import {
  EditorArquivos,
  EditorCaixa,
  EditorEtiquetas,
  EditorListaSuspensa,
  EditorPessoas,
  EditorRelacao,
} from "./editores-de-escolha";
import {
  EditorAvaliacao,
  EditorMoeda,
  EditorNumero,
  EditorProgressoManual,
} from "./editores-de-numero";
import { EditorContato, EditorLocal, EditorTexto, EditorTextoLongo } from "./editores-de-texto";
import type { EditorProps } from "./tipos";

type Editavel = Exclude<TipoCampo, "formula" | "votacao">;

const EDITORES: Record<Editavel, ComponentType<EditorProps>> = {
  texto: EditorTexto,
  texto_longo: EditorTextoLongo,
  numero: EditorNumero,
  moeda: EditorMoeda,
  data: EditorData,
  lista_suspensa: EditorListaSuspensa,
  etiquetas: EditorEtiquetas,
  caixa: EditorCaixa,
  email: EditorContato,
  telefone: EditorContato,
  url: EditorContato,
  pessoas: EditorPessoas,
  arquivos: EditorArquivos,
  avaliacao: EditorAvaliacao,
  progresso: EditorProgressoManual,
  local: EditorLocal,
  relacao: EditorRelacao,
};

// fórmula, votação e progresso fora do manual o servidor calcula: não aceitam escrita
export function ehCalculado(campo: CampoEmVigor) {
  if (campo.tipo === "progresso") return (campo.config.modo ?? "manual") !== "manual";
  return campo.tipo === "formula" || campo.tipo === "votacao";
}

export function EditorDoCampo(p: EditorProps) {
  const { tipo } = p.campo;
  if (tipo === "formula" || tipo === "votacao") return null;
  const Editor = EDITORES[tipo];
  return <Editor {...p} />;
}
