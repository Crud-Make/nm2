import { useNumerosWhatsapp } from "../../api/filtros";
import type { FiltrosDaCaixa } from "../../busca";

interface Props {
  filtros: FiltrosDaCaixa;
  aoMudar: (mudanca: Partial<FiltrosDaCaixa>) => void;
  classe: string;
}

type Numeros = ReturnType<typeof useNumerosWhatsapp>["data"];

// o número escolhido que saiu da lista (desconectado) aparece como "Número removido" (spec 012, item 15)
function rotuloDoEscolhido(numeros: Numeros, id: string): string {
  if (numeros === undefined) return "Número escolhido";
  return numeros.find((n) => n.id === id)?.numeroExibido ?? "Número removido";
}

// só aparece com 2 ou mais números conectados, ou com o filtro ligado para poder desligar (spec 012, item 14)
export function FiltroDeNumero({ filtros, aoMudar, classe }: Props) {
  const numeros = useNumerosWhatsapp();
  const escolhido = filtros.numero;
  const lista = numeros.data ?? [];
  if (escolhido === undefined && lista.length < 2) return null;
  const foraDaLista =
    escolhido !== undefined && !lista.some((n) => n.id === escolhido);
  return (
    <select
      aria-label="Número de WhatsApp"
      className={classe}
      value={escolhido ?? ""}
      onChange={(evento) =>
        aoMudar({
          numero: evento.target.value === "" ? undefined : evento.target.value,
          conversa: undefined,
        })
      }
    >
      <option value="">Todos os números</option>
      {lista.map((numero) => (
        <option key={numero.id} value={numero.id}>
          {numero.numeroExibido}
        </option>
      ))}
      {foraDaLista && (
        <option value={escolhido}>
          {rotuloDoEscolhido(numeros.data, escolhido)}
        </option>
      )}
    </select>
  );
}
