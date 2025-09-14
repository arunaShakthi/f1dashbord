"""
Unit tests for the FastF1 data extraction service.
"""

import unittest
from unittest.mock import Mock, patch, MagicMock
import pandas as pd
import numpy as np
from datetime import datetime, timedelta

from data_extractor import FastF1DataExtractor, RateLimiter
from models import WeatherData, RaceData, DriverData, ConstructorData, LapTimeData, TelemetryData


class TestRateLimiter(unittest.TestCase):
    """Test the rate limiter functionality"""
    
    def setUp(self):
        self.rate_limiter = RateLimiter(max_requests=2, time_window=60)
    
    def test_can_make_request_initial(self):
        """Test that initial requests are allowed"""
        self.assertTrue(self.rate_limiter.can_make_request())
    
    def test_rate_limiting(self):
        """Test that rate limiting works correctly"""
        # Make max requests
        for _ in range(2):
            self.assertTrue(self.rate_limiter.can_make_request())
            self.rate_limiter.record_request()
        
        # Next request should be blocked
        self.assertFalse(self.rate_limiter.can_make_request())


class TestWeatherData(unittest.TestCase):
    """Test weather data model"""
    
    def test_from_fastf1_weather_empty(self):
        """Test creating WeatherData from empty DataFrame"""
        empty_df = pd.DataFrame()
        weather = WeatherData.from_fastf1_weather(empty_df)
        
        self.assertEqual(weather.temperature, 25.0)
        self.assertEqual(weather.humidity, 60.0)
        self.assertEqual(weather.wind_speed, 5.0)
        self.assertEqual(weather.condition, "sunny")
    
    def test_from_fastf1_weather_with_data(self):
        """Test creating WeatherData from DataFrame with data"""
        weather_df = pd.DataFrame({
            'AirTemp': [20.0, 25.0, 30.0],
            'Humidity': [50.0, 60.0, 70.0],
            'WindSpeed': [5.0, 10.0, 15.0]
        })
        
        weather = WeatherData.from_fastf1_weather(weather_df)
        
        self.assertEqual(weather.temperature, 30.0)  # Last value
        self.assertEqual(weather.humidity, 70.0)
        self.assertEqual(weather.wind_speed, 15.0)
        self.assertEqual(weather.condition, "sunny")  # High temp


class TestRaceData(unittest.TestCase):
    """Test race data model"""
    
    def test_from_fastf1_session(self):
        """Test creating RaceData from FastF1 session"""
        # Mock session object
        mock_session = Mock()
        mock_session.event = {
            'EventName': 'Monaco Grand Prix',
            'Location': 'Monaco',
            'Country': 'Monaco'
        }
        mock_session.date = datetime(2024, 5, 26)
        mock_session.name = 'Race'
        mock_session.results = pd.DataFrame()  # Empty results
        mock_session.weather_data = pd.DataFrame({
            'AirTemp': [25.0],
            'Humidity': [60.0],
            'WindSpeed': [5.0]
        })
        
        race_data = RaceData.from_fastf1_session(mock_session, 1)
        
        self.assertEqual(race_data.id, 1)
        self.assertEqual(race_data.name, 'Monaco Grand Prix')
        self.assertEqual(race_data.track, 'Monaco')
        self.assertEqual(race_data.country, 'Monaco')
        self.assertEqual(race_data.country_code, 'MO')
        self.assertEqual(race_data.session_type, 'Race')
        self.assertEqual(race_data.status, 'upcoming')


class TestDriverData(unittest.TestCase):
    """Test driver data model"""
    
    def test_from_fastf1_result(self):
        """Test creating DriverData from FastF1 result"""
        result = pd.Series({
            'FullName': 'Max Verstappen',
            'Abbreviation': 'VER',
            'TeamName': 'Red Bull Racing',
            'DriverNumber': 1,
            'CountryCode': 'NED',
            'Position': 1,
            'Time': pd.Timedelta(seconds=90.0),
            'Status': 'Finished'
        })
        
        driver_data = DriverData.from_fastf1_result(result, 1)
        
        self.assertEqual(driver_data.id, 1)
        self.assertEqual(driver_data.name, 'Max Verstappen')
        self.assertEqual(driver_data.abbreviation, 'VER')
        self.assertEqual(driver_data.team, 'Red Bull Racing')
        self.assertEqual(driver_data.number, 1)
        self.assertEqual(driver_data.nationality, 'NED')
        self.assertEqual(driver_data.position, 1)
        self.assertEqual(driver_data.time, '0 days 00:01:30')
        self.assertEqual(driver_data.status, 'Finished')


class TestFastF1DataExtractor(unittest.TestCase):
    """Test the main data extractor class"""
    
    def setUp(self):
        self.extractor = FastF1DataExtractor(cache_dir='./test_cache')
    
    @patch('data_extractor.fastf1.get_event_schedule')
    def test_get_season_schedule(self, mock_get_schedule):
        """Test getting season schedule"""
        # Mock schedule data
        mock_schedule = pd.DataFrame({
            'RoundNumber': [1, 2, 3],
            'EventName': ['Race 1', 'Race 2', 'Race 3'],
            'Location': ['Track 1', 'Track 2', 'Track 3'],
            'Country': ['Country 1', 'Country 2', 'Country 3'],
            'EventDate': [datetime(2024, 3, 1), datetime(2024, 3, 15), datetime(2024, 3, 30)]
        })
        mock_get_schedule.return_value = mock_schedule
        
        # Mock session for each race
        with patch('data_extractor.fastf1.get_session') as mock_get_session:
            mock_session = Mock()
            mock_session.event = {'EventName': 'Test Race', 'Location': 'Test Track', 'Country': 'Test Country'}
            mock_session.date = datetime(2024, 3, 1)
            mock_session.name = 'Race'
            mock_session.results = None
            mock_session.weather_data = pd.DataFrame()
            mock_get_session.return_value = mock_session
            
            races = self.extractor.get_season_schedule(2024)
            
            self.assertEqual(len(races), 3)
            self.assertEqual(races[0].name, 'Test Race')
    
    @patch('data_extractor.fastf1.get_session')
    def test_get_race_data(self, mock_get_session):
        """Test getting race data"""
        # Mock session
        mock_session = Mock()
        mock_session.event = {
            'EventName': 'Monaco Grand Prix',
            'Location': 'Monaco',
            'Country': 'Monaco'
        }
        mock_session.date = datetime(2024, 5, 26)
        mock_session.name = 'Race'
        mock_session.results = pd.DataFrame()
        mock_session.weather_data = pd.DataFrame({
            'AirTemp': [25.0],
            'Humidity': [60.0],
            'WindSpeed': [5.0]
        })
        mock_session.load = Mock()
        mock_get_session.return_value = mock_session
        
        race_data = self.extractor.get_race_data(2024, 1, 'R')
        
        self.assertIsNotNone(race_data)
        self.assertEqual(race_data.name, 'Monaco Grand Prix')
        self.assertEqual(race_data.track, 'Monaco')
    
    @patch('data_extractor.fastf1.get_session')
    def test_get_drivers_data(self, mock_get_session):
        """Test getting drivers data"""
        # Mock session with results
        mock_session = Mock()
        mock_session.results = pd.DataFrame({
            'FullName': ['Max Verstappen', 'Lewis Hamilton'],
            'Abbreviation': ['VER', 'HAM'],
            'TeamName': ['Red Bull Racing', 'Mercedes'],
            'DriverNumber': [1, 44],
            'CountryCode': ['NED', 'GBR'],
            'Position': [1, 2],
            'Time': [pd.Timedelta(seconds=90.0), pd.Timedelta(seconds=91.0)],
            'Status': ['Finished', 'Finished']
        })
        mock_session.load = Mock()
        mock_get_session.return_value = mock_session
        
        drivers = self.extractor.get_drivers_data(2024, 1, 'R')
        
        self.assertEqual(len(drivers), 2)
        self.assertEqual(drivers[0].name, 'Max Verstappen')
        self.assertEqual(drivers[1].name, 'Lewis Hamilton')
    
    @patch('data_extractor.fastf1.get_session')
    def test_get_constructors_data(self, mock_get_session):
        """Test getting constructors data"""
        # Mock session with results
        mock_session = Mock()
        mock_session.results = pd.DataFrame({
            'FullName': ['Max Verstappen', 'Lewis Hamilton'],
            'Abbreviation': ['VER', 'HAM'],
            'TeamName': ['Red Bull Racing', 'Mercedes'],
            'DriverNumber': [1, 44],
            'CountryCode': ['NED', 'GBR'],
            'Position': [1, 2],
            'Time': [pd.Timedelta(seconds=90.0), pd.Timedelta(seconds=91.0)],
            'Status': ['Finished', 'Finished']
        })
        mock_session.load = Mock()
        mock_get_session.return_value = mock_session
        
        constructors = self.extractor.get_constructors_data(2024, 1, 'R')
        
        self.assertEqual(len(constructors), 2)
        self.assertEqual(constructors[0].name, 'Mercedes')  # Sorted by best position
        self.assertEqual(constructors[1].name, 'Red Bull Racing')
    
    @patch('data_extractor.fastf1.get_session')
    def test_get_lap_times_data(self, mock_get_session):
        """Test getting lap times data"""
        # Mock session with laps
        mock_session = Mock()
        mock_session.laps = pd.DataFrame({
            'Driver': ['VER', 'VER', 'HAM'],
            'LapNumber': [1, 2, 1],
            'LapTime': [pd.Timedelta(seconds=90.0), pd.Timedelta(seconds=89.0), pd.Timedelta(seconds=91.0)],
            'Sector1Time': [pd.Timedelta(seconds=30.0), pd.Timedelta(seconds=29.0), pd.Timedelta(seconds=31.0)],
            'Sector2Time': [pd.Timedelta(seconds=30.0), pd.Timedelta(seconds=30.0), pd.Timedelta(seconds=30.0)],
            'Sector3Time': [pd.Timedelta(seconds=30.0), pd.Timedelta(seconds=30.0), pd.Timedelta(seconds=30.0)],
            'Position': [1, 1, 2],
            'IsPersonalBest': [False, True, False],
            'Compound': ['SOFT', 'SOFT', 'MEDIUM']
        })
        mock_session.load = Mock()
        mock_get_session.return_value = mock_session
        
        lap_times = self.extractor.get_lap_times_data(2024, 1, 'R')
        
        self.assertEqual(len(lap_times), 3)
        self.assertEqual(lap_times[0].driver_name, 'VER')
        self.assertEqual(lap_times[0].lap_number, 1)
        self.assertEqual(lap_times[0].time, 90.0)
    
    @patch('data_extractor.fastf1.get_session')
    def test_get_telemetry_data(self, mock_get_session):
        """Test getting telemetry data"""
        # Mock session with telemetry
        mock_session = Mock()
        mock_laps = Mock()
        mock_laps.pick_driver.return_value = pd.DataFrame({
            'Driver': ['VER']
        })
        mock_lap = Mock()
        mock_lap.get_telemetry.return_value = pd.DataFrame({
            'Distance': [0.0, 100.0, 200.0],
            'Speed': [0.0, 50.0, 100.0],
            'Throttle': [0.0, 50.0, 100.0],
            'Brake': [0.0, 0.0, 0.0],
            'nGear': [1, 2, 3],
            'RPM': [5000, 6000, 7000],
            'Time': [datetime.now(), datetime.now(), datetime.now()]
        })
        mock_laps.pick_lap.return_value = mock_lap
        mock_session.laps = mock_laps
        mock_session.load = Mock()
        mock_get_session.return_value = mock_session
        
        telemetry = self.extractor.get_telemetry_data(2024, 1, 'R', 'VER', 1)
        
        self.assertEqual(len(telemetry), 3)
        self.assertEqual(telemetry[0].driver_name, 'VER')
        self.assertEqual(telemetry[0].distance, 0.0)
        self.assertEqual(telemetry[0].speed, 0.0)


if __name__ == '__main__':
    # Create test suite
    test_suite = unittest.TestSuite()
    
    # Add test cases
    test_suite.addTest(unittest.makeSuite(TestRateLimiter))
    test_suite.addTest(unittest.makeSuite(TestWeatherData))
    test_suite.addTest(unittest.makeSuite(TestRaceData))
    test_suite.addTest(unittest.makeSuite(TestDriverData))
    test_suite.addTest(unittest.makeSuite(TestFastF1DataExtractor))
    
    # Run tests
    runner = unittest.TextTestRunner(verbosity=2)
    result = runner.run(test_suite)
    
    # Print summary
    print(f"\nTests run: {result.testsRun}")
    print(f"Failures: {len(result.failures)}")
    print(f"Errors: {len(result.errors)}")
    
    if result.failures:
        print("\nFailures:")
        for test, traceback in result.failures:
            print(f"  {test}: {traceback}")
    
    if result.errors:
        print("\nErrors:")
        for test, traceback in result.errors:
            print(f"  {test}: {traceback}")
