import random

import anthropic
from dotenv import load_dotenv

load_dotenv(".env.local")  # loads ANTHROPIC_API_KEY
client = anthropic.Anthropic()

weather_tool = {
    "name": "get_weather",
    "description": "Get the current weather for a city.",
    "input_schema": {
        "type": "object",
        "properties": {
            "city": {"type": "string", "description": "City name"}
        },
        "required": ["city"],
    },
}

messages = [
    {
        "role": "user",
        "content": "Plan a road trip out of San Francisco with two stops, "
                   "weighing weather and drive time.",
    }
]


while True:
    response = client.messages.create(
        model="claude-opus-5",
        max_tokens=16000,
        thinking={"type": "adaptive", "display": "summarized"},  # summarized = return a summary of the reasoning
        output_config={"effort": "high"},  # low | medium | high | xhigh | max
        tools=[weather_tool],
        messages=messages,
    )

    for block in response.content:
        if block.type == "thinking":
            print(f"Thinking: {block.thinking}")
        elif block.type == "text":
            print(block.text)

    print(f"Stop reason: {response.stop_reason}")
    if response.stop_reason != "tool_use":
        break

    tool_results = []
    for block in response.content:
        if block.type == "tool_use":
            # Made-up weather. A real app would call a weather service.
            result = f"{random.randint(55, 85)}F, {random.choice(['sunny', 'cloudy', 'foggy', 'rainy'])}"
            print(f"Tool call: {block.name} {block.input} -> {result}")
            tool_results.append({"type": "tool_result", "tool_use_id": block.id, "content": result})

    # Send Claude's response back unchanged, thinking blocks included.
    messages.append({"role": "assistant", "content": response.content})
    messages.append({"role": "user", "content": tool_results})
