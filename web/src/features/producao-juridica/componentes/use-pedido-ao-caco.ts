import { useState } from "react";

import { useRedigirDocumento } from "../api/caco";
import type { CategoriaProducao, DocumentoProducao } from "../api/tipos";
import { lerAnexo } from "../ia/ler-anexo";

export const MAXIMO_DO_PEDIDO = 8000;
export const MAXIMO_DE_ANEXOS = 5;
const MAXIMO_DOS_ANEXOS = 60000;

export interface AnexoLido {
  nome: string;
  texto: string;
}

interface Inicio {
  categoria: CategoriaProducao;
  tipo: string;
  clienteId?: string;
  processoId?: string;
  aoRedigir: (doc: DocumentoProducao) => void;
}

// estado do pedido ao Caco (spec 090, item 2): texto, tipo, área, vínculos e anexos
export function usePedidoAoCaco(inicio: Inicio) {
  const [pedido, setPedido] = useState("");
  const [tipo, setTipo] = useState(inicio.tipo);
  const [area, setArea] = useState("");
  const [clienteId, setClienteId] = useState(inicio.clienteId ?? "");
  const [processoId, setProcessoId] = useState(inicio.processoId ?? "");
  const anexos = useAnexos();
  const [aviso, setAviso] = useState("");
  // uma chave por pedido: o duplo clique devolve o mesmo documento
  const [chave, setChave] = useState(() => crypto.randomUUID());
  const redigir = useRedigirDocumento();
  const gerar = () => {
    if (pedido.trim() === "") return setAviso("Descreva o que o Caco deve redigir.");
    setAviso("");
    redigir.mutate(
      {
        chave,
        categoria: inicio.categoria,
        tipoDocumento: tipo,
        pedido: pedido.trim(),
        ...(area !== "" && { area }),
        ...(clienteId !== "" && { clienteId }),
        ...(processoId !== "" && { processoId }),
        anexos: anexos.lista,
      },
      {
        onSuccess: (doc) => {
          setChave(crypto.randomUUID());
          inicio.aoRedigir(doc);
        },
      },
    );
  };
  const campos = { pedido, tipo, area, clienteId, processoId };
  const mudar = { setPedido, setTipo, setArea, setClienteId, setProcessoId };
  return { campos, mudar, anexos, aviso, redigir, gerar };
}

function useAnexos() {
  const [lista, setLista] = useState<AnexoLido[]>([]);
  const [lendo, setLendo] = useState(false);
  const [erro, setErro] = useState("");
  const adicionar = async (arquivos: File[]) => {
    setErro("");
    const vagas = MAXIMO_DE_ANEXOS - lista.length;
    if (arquivos.length > vagas) setErro(`Até ${MAXIMO_DE_ANEXOS} anexos por pedido.`);
    setLendo(true);
    const novos: AnexoLido[] = [];
    for (const arquivo of arquivos.slice(0, Math.max(vagas, 0))) {
      const leitura = await lerAnexo(arquivo);
      if (leitura.ok) novos.push({ nome: leitura.nome, texto: leitura.texto });
      else setErro(`${arquivo.name}: ${leitura.motivo}`);
    }
    setLendo(false);
    setLista((atual) => cortar([...atual, ...novos]));
  };
  const remover = (nome: string) => setLista((atual) => atual.filter((a) => a.nome !== nome));
  return { lista, lendo, erro, adicionar, remover };
}

// a soma dos textos vai até 60.000 caracteres (contrato)
function cortar(lista: AnexoLido[]): AnexoLido[] {
  let resta = MAXIMO_DOS_ANEXOS;
  return lista.map((a) => {
    const texto = a.texto.slice(0, Math.max(resta, 0));
    resta -= texto.length;
    return { ...a, texto };
  });
}
