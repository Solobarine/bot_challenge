# Rock Paper Scissors Bot Challenge

# Summary
This is a bot designed to play Rock, Paper, Scissors, predicting the best outcome given an opponent's moves history.

## Decisions Made
In order to keep the Bot implementation simple and sticking with the already defined input pattern in the Writeup, the Bot accepts a JSON input via stdin and outputs the most desirable play. I also covered cases where an opponents history is empty.

Another key decision I made was to make the Bot identify different strategies from the opponent history and select the most suitable response for them. I was able to accomodate the following patterns
- Random selections
- Cycle patterns
- Single move spammers
- Reactive plays using Markov

## Tradeoffs
There are some tradoffs I had to make when designing this Bot. In order to make it as simple as possible as well as keep execution under 100ms, I opted for a stateless, deterministic approach.

Due to the fact that only opponent history is used in determining optimal play, It might not perform well against strong reactive opponents.

Also, the fact that the opponents history consists of only 10 most recent plays, It gives a hard contraint that reduces the accuracy of predictions especially against opponents with random and transition strategies. It also makes higher-order modeling or long-term persistence yield diminishing returns relative to design complexity.

One key area lacking in this implementation is the fact that this bot does not currently evaluate the effectiveness of its predictions over time, nor does it dynamically adjust strategy weights. This could make it vulnerable to opponents that exploit predictable counter-strategies.

## Getting Started
To start running the bot to get predictions, simply run the executable:
```
# Empty history
echo '{"opponent":"test","history":[]}' | ./bot

# With history
echo '{"opponent":"test","history":["rock","rock","rock"]}' | ./bot
```
