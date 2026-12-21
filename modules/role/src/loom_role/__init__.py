"""The code that the roles of the workflow modules share (ADR 0015).

chat.py runs one conversation with a model on the Dagger engine, role.py
checks a reply and builds the envelope of a step, and lessons.py reads the
lesson texts of the memory recall. Import each file by its name. This file
imports nothing, so that role.py and lessons.py load with no Dagger SDK.
"""
