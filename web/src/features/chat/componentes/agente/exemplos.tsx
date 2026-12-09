const EXEMPLOS = [
  "Quanto entrou este mês?",
  "Tenho prazo fatal esta semana?",
  "Quantas tarefas atrasadas tem a lista X?",
  "Cria uma tarefa pra Ana revisar o contrato até sexta",
  "Marca uma reunião com o Carlos amanhã às 15h",
  "Qual o andamento do processo do João Souza?",
  "Passa a Maria Lima pra etapa Proposta enviada",
  "Manda pro Pedro que a audiência foi remarcada",
  "Ensina o atendimento: a consulta custa R$ 300",
];

// conversa do agente sem mensagens: frases que a pessoa pode mandar, um clique preenche o campo
export function ExemplosDoAgente({ aoEscolher }: { aoEscolher: (texto: string) => void }) {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-3 p-8 text-center">
      <p className="text-sm font-medium">Pergunte sobre o escritório ou peça algo para fazer</p>
      <ul className="flex max-w-sm flex-col gap-1.5">
        {EXEMPLOS.map((texto) => (
          <li key={texto}>
            <button
              type="button"
              className="w-full rounded-md border bg-card px-3 py-2 text-left text-sm hover:bg-pairar"
              onClick={() => aoEscolher(texto)}
            >
              {texto}
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
