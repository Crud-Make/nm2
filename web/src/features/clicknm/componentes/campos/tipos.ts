import type { AnexoTarefa } from "../../api/anexos";
import type { CampoEmVigor } from "../../api/campos-valores";

// o que o editor precisa da tarefa: a lista (relação) e os anexos (arquivos)
export interface Contexto {
  listaId: string;
  tarefaId?: string;
  anexos: readonly AnexoTarefa[];
}

// null limpa o campo; o resto é o JSON do tipo
export interface EditorProps {
  campo: CampoEmVigor;
  valor: unknown;
  aoGravar: (valor: unknown) => void;
  contexto: Contexto;
}

export const ESTILO_DA_ENTRADA =
  "h-8 w-full rounded-md border border-input bg-card px-2 text-[13px]";
