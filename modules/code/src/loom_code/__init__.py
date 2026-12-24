"""The code that the steps share which work on the code of a repo (ADR 0047).

about.py reads what a person writes about a repo, change.py holds the form of
a change, and box.py does the work in containers. This file imports nothing,
so that about.py and change.py load with no Dagger SDK.
"""
