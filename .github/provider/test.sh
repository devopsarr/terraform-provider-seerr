#!/bin/bash
# Test script for Seerr webhook events
if [[ $seerr_eventtype == "Test" ]] ; then
  exit 0
fi
