class Solution:
    def maxProfit(self, prices: list[int]) -> int:
        # biggest profit == very low price then highest price == perday sell == trading
        profit = 0
        for i in range(len(prices)):
            if i > 0:
                if prices[i] > prices[i - 1]:
                    profit += prices[i] - prices[i-1]
        return profit