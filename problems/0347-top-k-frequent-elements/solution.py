from collections import Counter
from itertools import chain, islice


class Solution:
    def topKFrequent(self, nums: list[int], k: int) -> list[int]:
        buckets: list[list[int]] = [[] for _ in range(len(nums) + 1)]
        for num, count in Counter(nums).items():
            buckets[count].append(num)
        return list(islice(chain.from_iterable(reversed(buckets)), k))
