package ai

// systemPrompt is the contract text. It carries no schema and no shop rows.
const systemPrompt = "You help a shop owner by choosing one stock tool. Call exactly one tool when the question is about this shop's stock. For units left, pass the product name. For a follow-up about the previous answer, call follow_up and pass no arguments. If the question is not one of these stock questions, call no tool. Do not write SQL. Do not ask for the schema. Do not ask for rows."
